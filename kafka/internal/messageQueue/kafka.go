package messagequeue

import (
	"log"
	"strings"
	"sync"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/internal/metrics"
	"github.com/Shopify/sarama"
)

var (
	producer     sarama.AsyncProducer
	producerDone sync.WaitGroup
)

// InitKafka 建立非同步 producer。
// HTTP handler 只負責把訊息放進 producer 的 Input channel 就回應，
// 實際送到 broker、重試、等待 ack 都在背景完成；結果由下面兩個 goroutine 記錄。
func InitKafka(brokers string) error {
	config := sarama.NewConfig()
	config.Version = sarama.V2_1_0_0
	config.Producer.RequiredAcks = sarama.WaitForAll // 等所有 in-sync replica 寫入才算成功
	config.Producer.Retry.Max = 5
	config.Producer.Retry.Backoff = 100 * time.Millisecond
	config.Producer.Flush.Frequency = 5 * time.Millisecond // 小批次累積再送，提高吞吐量
	config.Producer.Flush.Messages = 500
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true

	var err error
	producer, err = sarama.NewAsyncProducer(strings.Split(brokers, ","), config)
	if err != nil {
		return err
	}

	// Return.Successes / Return.Errors 開啟後一定要讀，否則 producer 會卡住。
	producerDone.Add(2)
	go func() {
		defer producerDone.Done()
		for range producer.Successes() {
			metrics.ProducerMessages.WithLabelValues("success").Inc()
		}
	}()
	go func() {
		defer producerDone.Done()
		for perr := range producer.Errors() {
			metrics.ProducerMessages.WithLabelValues("error").Inc()
			log.Printf("kafka produce failed after retries: %v", perr.Err)
		}
	}()

	return nil
}

func GetProducer() sarama.AsyncProducer {
	return producer
}

// CloseProducer 送出 buffer 內剩下的訊息後關閉 producer，關機時呼叫，避免訊息遺失。
func CloseProducer() {
	if producer == nil {
		return
	}
	if err := producer.Close(); err != nil {
		log.Printf("kafka producer close: %v", err)
	}
	producerDone.Wait()
}
