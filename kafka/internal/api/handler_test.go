package api

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/4040www/NativeCloud_HR/kafka/model"
	"github.com/gin-gonic/gin"
)

func TestCheckIn(t *testing.T) {
	orig := sendCheckIn
	t.Cleanup(func() { sendCheckIn = orig })
	var sent []model.CheckInRequest
	var sendErr error
	sendCheckIn = func(_ context.Context, r *model.CheckInRequest) error {
		sent = append(sent, *r)
		return sendErr
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	SetupRoutes(r, map[string]string{"gate-1": "key-one", "gate-2": "key-two"}, time.FixedZone("CST", 8*3600))
	post := func(key, body string) int {
		req := httptest.NewRequest("POST", "/api/clock/", strings.NewReader(body))
		if key != "" {
			req.Header.Set("X-Device-Key", key)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	good := `{"employee_id":"56ea2475-c67b-45cc-b728-b5a178f36101","access_time":"2026-05-18T00:30:00Z","direction":"in","gate_type":"entry","gate_name":"g","access_result":"Admitted"}`

	for _, key := range []string{"", "wrong", "gate-1"} {
		if got := post(key, good); got != 401 {
			t.Errorf("key %q = %d, want 401", key, got)
		}
	}
	for _, bad := range []string{"", "{}", strings.Replace(good, `"in"`, `"x"`, 1), good[:len(good)-1] + `,"pad":"` + strings.Repeat("x", 20<<10) + `"}`} {
		if got := post("key-one", bad); got != 400 {
			t.Errorf("body %.40q = %d, want 400", bad, got)
		}
	}
	if len(sent) != 0 {
		t.Fatalf("rejected requests were queued: %+v", sent)
	}
	if got := post("key-two", good); got != 202 || len(sent) != 1 || sent[0].Direction != "IN" || sent[0].AccessTime != "2026-05-18 08:30:00" {
		t.Fatalf("got %d, sent %+v", got, sent)
	}
	sendErr = errors.New("broker down")
	if got := post("key-one", good); got != 503 {
		t.Errorf("unconfirmed message = %d, want 503", got)
	}
}
