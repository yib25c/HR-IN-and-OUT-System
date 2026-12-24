package messagequeue

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/internal/metrics"
	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/Shopify/sarama"
)

const (
	// 一批最多幾筆就寫入 DB
	batchSize = 500
	// 不滿一批時，最久等多久就寫入，避免離峰時資料延遲
	flushInterval = 200 * time.Millisecond
	// DB 暫時性錯誤的重試間隔上限
	maxRetryBackoff = 5 * time.Second
)

var (
	consumerCancel context.CancelFunc
	consumerGroup  sarama.ConsumerGroup
	consumerDone   sync.WaitGroup
)

// StartConsumer 啟動 consumer group。
//
// Worker pool：sarama 會為這個實例分到的每個 partition 各開一個 goroutine 執行 ConsumeClaim，
// 所以 topic 有幾個 partition 就有幾個 worker 並行寫 DB（partition 數在 docker-compose 設定）。
// 也可以多開幾個 kafka 服務實例，partition 會自動分配給它們。
func StartConsumer(brokers []string, groupID string, loc *time.Location) error {
	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Consumer.Return.Errors = true
	// 新的 consumer group 從最早的訊息開始讀，避免服務第一次啟動前進來的打卡被略過
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	group, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return err
	}
	consumerGroup = group

	ctx, cancel := context.WithCancel(context.Background())
	consumerCancel = cancel

	consumerDone.Add(2)
	go func() {
		defer consumerDone.Done()
		for {
			// rebalance 時 Consume 會返回，要重新呼叫
			if err := group.Consume(ctx, []string{CheckInTopic}, &consumerGroupHandler{loc: loc}); err != nil {
				if errors.Is(err, sarama.ErrClosedConsumerGroup) {
					return
				}
				log.Printf("Error from consumer: %v", err)
				time.Sleep(time.Second)
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()
	go func() {
		defer consumerDone.Done()
		for err := range group.Errors() {
			log.Printf("consumer group error: %v", err)
		}
	}()

	return nil
}

// StopConsumer 停止消費並提交已處理的 offset，關機時呼叫。
func StopConsumer() {
	if consumerCancel == nil {
		return
	}
	consumerCancel()
	if err := consumerGroup.Close(); err != nil {
		log.Printf("consumer group close: %v", err)
	}
	consumerDone.Wait()
}

type consumerGroupHandler struct{ loc *time.Location }

func (h *consumerGroupHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

// entry 是一筆待寫入的紀錄與它的原始訊息；寫入失敗時，原始訊息會送進 DLQ。
type entry struct {
	record  model.CheckInRequest
	message *sarama.ConsumerMessage
}

// ConsumeClaim 是單一 partition 的 worker：累積訊息，滿 batchSize 或每 flushInterval 寫入一次 DB。
// 只有在整批都有著落（寫入 DB 或 DLQ）後才 MarkMessage，所以服務當機時尚未處理的訊息會重新消費，不會遺失；
// 重新消費的訊息因為 access_id 相同，ON CONFLICT DO NOTHING 會略過，不會重複。
func (h *consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	ctx := session.Context()
	batch := make([]entry, 0, batchSize)
	var last *sarama.ConsumerMessage // 這批最後一則訊息（含已送進 DLQ 的），全部處理完後標記到這裡

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() error {
		if last == nil {
			return nil
		}
		if err := writeBatch(ctx, batch); err != nil {
			return err // session 結束（rebalance / 關機），不標記，交給下一個 consumer 重讀
		}
		session.MarkMessage(last, "")
		batch = batch[:0]
		last = nil
		return nil
	}

	for {
		select {
		case message, ok := <-claim.Messages():
			if !ok {
				_ = flush()
				return nil
			}

			record, err := decode(message, h.loc)
			if err != nil {
				metrics.ConsumerRecords.WithLabelValues("malformed").Inc()
				if err := deadLetter(ctx, message, err.Error()); err != nil {
					return nil
				}
			} else {
				batch = append(batch, entry{record, message})
			}
			last = message

			if len(batch) >= batchSize {
				if err := flush(); err != nil {
					return nil
				}
			}

		case <-ticker.C:
			if err := flush(); err != nil {
				return nil
			}

		case <-ctx.Done():
			return nil
		}
	}
}

// decode 解析並驗證訊息。HTTP 接口已經驗證過，這裡再做一次是為了升級前就在 topic 裡的舊訊息。
func decode(message *sarama.ConsumerMessage, loc *time.Location) (model.CheckInRequest, error) {
	var record model.CheckInRequest
	if err := json.Unmarshal(message.Value, &record); err != nil {
		return record, err
	}
	if err := record.Normalize(loc); err != nil {
		return record, err
	}
	record.AccessID = record.EventID
	if record.AccessID == "" {
		record.AccessID = messageID(message)
	}
	return record, nil
}

// 測試時會替換這兩個函式
var (
	insertBatch = model.InsertCheckInBatch
	deadLetter  = retryDeadLetter
)

// writeBatch 寫入一批紀錄：
//   - 暫時性錯誤（DB 連不上等）→ 指數退避重試，直到成功或 session 結束
//   - 資料錯誤（例如員工不存在）→ 對半拆開各自重寫，直到只剩有問題的那筆，送進 DLQ。
//     500 筆中有 1 筆壞資料時約需 20 次寫入，逐筆寫入則要 500 次。
func writeBatch(ctx context.Context, batch []entry) error {
	if len(batch) == 0 {
		return nil
	}
	start := time.Now()
	defer func() {
		metrics.ConsumerBatchSize.Observe(float64(len(batch)))
		metrics.ConsumerFlushDuration.Observe(time.Since(start).Seconds())
	}()
	return writeEntries(ctx, batch)
}

func writeEntries(ctx context.Context, batch []entry) error {
	records := make([]model.CheckInRequest, len(batch))
	for i := range batch {
		records[i] = batch[i].record
	}

	backoff := 100 * time.Millisecond
	for {
		err := insertBatch(records)
		if err == nil {
			metrics.ConsumerRecords.WithLabelValues("inserted").Add(float64(len(batch)))
			return nil
		}
		if model.IsDataError(err) {
			if len(batch) == 1 {
				metrics.ConsumerRecords.WithLabelValues("rejected").Inc()
				return deadLetter(ctx, batch[0].message, err.Error())
			}
			mid := len(batch) / 2
			if err := writeEntries(ctx, batch[:mid]); err != nil {
				return err
			}
			return writeEntries(ctx, batch[mid:])
		}

		metrics.ConsumerFlushRetries.Inc()
		log.Printf("batch insert failed (%d records), retrying in %s: %v", len(batch), backoff, err)
		if err := sleep(ctx, backoff); err != nil {
			return err
		}
		backoff = min(backoff*2, maxRetryBackoff)
	}
}

// retryDeadLetter 一直重試到寫入 DLQ 或 session 結束；沒寫成功就不能標記，否則這筆打卡會遺失。
func retryDeadLetter(ctx context.Context, message *sarama.ConsumerMessage, reason string) error {
	log.Printf("message %s/%d/%d moved to %s: %s", message.Topic, message.Partition, message.Offset, DeadLetterTopic, reason)
	backoff := 100 * time.Millisecond
	for {
		if err := sendToDLQ(ctx, message, reason); err == nil {
			return nil
		}
		if err := sleep(ctx, backoff); err != nil {
			return err
		}
		backoff = min(backoff*2, maxRetryBackoff)
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// messageID 依 topic/partition/offset 產生固定的 UUID（v5 格式），同一則訊息每次算出來都一樣。
func messageID(m *sarama.ConsumerMessage) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("%s/%d/%d", m.Topic, m.Partition, m.Offset)))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x50 // version 5
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
