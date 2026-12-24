package messagequeue

import (
	"log"
	"sync"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/internal/metrics"
	"github.com/Shopify/sarama"
)

var (
	producer     sarama.AsyncProducer
	producerDone sync.WaitGroup
)

// InitKafka 建立 producer。
// 底層仍是批次送出以維持吞吐量，但每則訊息都帶一個 channel（Metadata），
// 收到 broker 的 ack 或失敗後通知送出者，所以「回應成功」代表 Kafka 已經收下。
func InitKafka(brokers []string) error {
	var err error
	producer, err = sarama.NewAsyncProducer(brokers, producerConfig())
	if err != nil {
		return err
	}

	// Return.Successes / Return.Errors 開啟後一定要讀，否則 producer 會卡住。
	producerDone.Add(2)
	go func() {
		defer producerDone.Done()
		for msg := range producer.Successes() {
			metrics.ProducerMessages.WithLabelValues("success").Inc()
			notify(msg, nil)
		}
	}()
	go func() {
		defer producerDone.Done()
		for perr := range producer.Errors() {
			metrics.ProducerMessages.WithLabelValues("error").Inc()
			log.Printf("kafka produce to %s failed after retries: %v", perr.Msg.Topic, perr.Err)
			notify(perr.Msg, perr.Err)
		}
	}()
	return nil
}

func producerConfig() *sarama.Config {
	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Producer.RequiredAcks = sarama.WaitForAll // 等所有 in-sync replica 寫入才算成功
	config.Producer.Idempotent = true                // broker 會去掉 producer 重試造成的重複
	config.Net.MaxOpenRequests = 1                   // Idempotent 的必要條件
	config.Producer.Retry.Max = 5
	config.Producer.Retry.Backoff = 100 * time.Millisecond
	config.Producer.Flush.Frequency = 5 * time.Millisecond // 小批次累積再送，提高吞吐量
	config.Producer.Flush.Messages = 500
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true
	return config
}

func notify(msg *sarama.ProducerMessage, err error) {
	if ack, ok := msg.Metadata.(chan error); ok {
		ack <- err // channel 有 1 格 buffer，送出者逾時離開也不會卡住
	}
}

// CloseProducer 送出 buffer 內剩下的訊息後關閉 producer，關機時最後呼叫（consumer 寫 DLQ 也會用到它）。
func CloseProducer() {
	if producer == nil {
		return
	}
	producer.AsyncClose()
	producerDone.Wait()
}
