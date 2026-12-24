package messagequeue

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/Shopify/sarama"
	"github.com/jackc/pgx/v5/pgconn"
)

var uuidV5 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-5[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestMessageIDIsStableUUID(t *testing.T) {
	m := &sarama.ConsumerMessage{Topic: CheckInTopic, Partition: 3, Offset: 42}

	id := messageID(m)
	if !uuidV5.MatchString(id) {
		t.Fatalf("messageID %q is not a v5 UUID", id)
	}
	if again := messageID(m); again != id {
		t.Fatalf("same message gave different IDs: %q vs %q", id, again)
	}
	other := messageID(&sarama.ConsumerMessage{Topic: CheckInTopic, Partition: 3, Offset: 43})
	if other == id {
		t.Fatalf("different offsets gave the same ID %q", id)
	}
}

func TestProducerConfigIsValid(t *testing.T) {
	if err := producerConfig().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestDecode(t *testing.T) {
	const event = "11111111-2222-3333-4444-555555555555"
	body := `"employee_id":"56ea2475-c67b-45cc-b728-b5a178f36101","access_time":"2026-05-18T08:30:00+08:00","direction":"in","gate_type":"entry","gate_name":"g","access_result":"Admitted"}`
	msg := func(v string) *sarama.ConsumerMessage {
		return &sarama.ConsumerMessage{Topic: CheckInTopic, Value: []byte(v)}
	}

	r, err := decode(msg(`{"event_id":"`+event+`",`+body), time.UTC)
	if err != nil || r.AccessID != event || r.Direction != "IN" || r.AccessTime != "2026-05-18 00:30:00" {
		t.Fatalf("%+v %v", r, err)
	}
	if r, err = decode(msg("{"+body), time.UTC); err != nil || !uuidV5.MatchString(r.AccessID) {
		t.Fatalf("no event_id: %+v %v", r, err)
	}
	for _, bad := range []string{"not json", "{}"} {
		if _, err := decode(msg(bad), time.UTC); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// 一批裡的壞資料只有自己進 DLQ，其餘照常寫入，而且不會退化成逐筆寫入。
func TestWriteBatchIsolatesBadRecords(t *testing.T) {
	origInsert, origDLQ := insertBatch, deadLetter
	t.Cleanup(func() { insertBatch, deadLetter = origInsert, origDLQ })

	calls, inserted, transient := 0, 0, 1
	insertBatch = func(records []model.CheckInRequest) error {
		calls++
		if transient > 0 {
			transient--
			return errors.New("connection refused")
		}
		for _, r := range records {
			if r.EmployeeID == "bad" {
				return &pgconn.PgError{Code: "23503"}
			}
		}
		inserted += len(records)
		return nil
	}
	var dead []int64
	deadLetter = func(_ context.Context, m *sarama.ConsumerMessage, _ string) error {
		dead = append(dead, m.Offset)
		return nil
	}

	batch := make([]entry, batchSize)
	for i := range batch {
		batch[i].message = &sarama.ConsumerMessage{Offset: int64(i)}
	}
	batch[321].record.EmployeeID = "bad"
	if err := writeBatch(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if inserted != batchSize-1 || len(dead) != 1 || dead[0] != 321 {
		t.Fatalf("inserted=%d dead=%v", inserted, dead)
	}
	if calls > 25 {
		t.Fatalf("%d insert calls for one bad record", calls)
	}

	// DLQ 寫不進去時要回傳錯誤，呼叫端才不會提交 offset
	deadLetter = func(context.Context, *sarama.ConsumerMessage, string) error { return context.Canceled }
	if err := writeBatch(context.Background(), batch); err == nil {
		t.Fatal("DLQ failure was swallowed")
	}
}
