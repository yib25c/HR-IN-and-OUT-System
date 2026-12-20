package messagequeue

import (
	"regexp"
	"testing"

	"github.com/Shopify/sarama"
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
