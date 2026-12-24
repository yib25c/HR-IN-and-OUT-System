package messagequeue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/Shopify/sarama"
)

const (
	CheckInTopic = "checkin-topic"
	// DeadLetterTopic 保存無法寫入資料庫的訊息（原始內容 + 原因），修正後可以重送
	DeadLetterTopic = CheckInTopic + ".dlq"
)

// sendTimeout 是等待 broker ack 的上限，要比後端轉送的逾時（5 秒）短，設備才會收到明確的 503。
const sendTimeout = 3 * time.Second

// ErrNotConfirmed 代表沒有在時限內收到 ack。訊息仍可能稍後寫入，
// 設備應帶同一個 event_id 重送，避免重複。
var ErrNotConfirmed = errors.New("kafka did not confirm the message in time")

// SendCheckIn 送出打卡紀錄並等待 Kafka 確認。回傳 nil 代表訊息已經由 broker 保存。
func SendCheckIn(ctx context.Context, record *model.CheckInRequest) error {
	bytes, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return send(ctx, &sarama.ProducerMessage{Topic: CheckInTopic, Value: sarama.ByteEncoder(bytes)})
}

// sendToDLQ 保留原始訊息、來源位置與失敗原因。
func sendToDLQ(ctx context.Context, m *sarama.ConsumerMessage, reason string) error {
	return send(ctx, &sarama.ProducerMessage{
		Topic: DeadLetterTopic,
		Value: sarama.ByteEncoder(m.Value),
		Headers: []sarama.RecordHeader{
			{Key: []byte("reason"), Value: []byte(reason)},
			{Key: []byte("source"), Value: []byte(fmt.Sprintf("%s/%d/%d", m.Topic, m.Partition, m.Offset))},
		},
	})
}

func send(ctx context.Context, msg *sarama.ProducerMessage) error {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	ack := make(chan error, 1)
	msg.Metadata = ack
	select {
	case producer.Input() <- msg:
	case <-ctx.Done():
		return ErrNotConfirmed
	}
	select {
	case err := <-ack:
		return err
	case <-ctx.Done():
		return ErrNotConfirmed
	}
}
