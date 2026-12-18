package messagequeue

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/Shopify/sarama"
)

const CheckInTopic = "checkin-topic"

// enqueueTimeout：producer 的內部 buffer 滿了（broker 跟不上）時最多等這麼久，
// 超過就回錯誤給呼叫端，而不是讓 HTTP 請求無限期卡住。
const enqueueTimeout = time.Second

var ErrQueueFull = errors.New("kafka producer queue is full")

// SendCheckIn 把打卡紀錄放進非同步 producer。回傳 nil 代表已進入佇列，
// 送達結果由 kafka.go 的背景 goroutine 記錄到 metrics。
func SendCheckIn(record *model.CheckInRequest) error {
	bytes, err := json.Marshal(record)
	if err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: CheckInTopic,
		Value: sarama.ByteEncoder(bytes),
	}

	timer := time.NewTimer(enqueueTimeout)
	defer timer.Stop()

	select {
	case GetProducer().Input() <- msg:
		return nil
	case <-timer.C:
		return ErrQueueFull
	}
}
