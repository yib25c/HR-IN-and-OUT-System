package model

import (
	"strings"
	"testing"
	"time"
)

func valid() CheckInRequest {
	return CheckInRequest{
		EmployeeID: "56ea2475-c67b-45cc-b728-b5a178f36101", AccessTime: "2026-05-18T00:30:00Z",
		Direction: "in", GateType: "entry", GateName: "AZ_door_1", AccessResult: "Admitted",
	}
}

func TestNormalize(t *testing.T) {
	taipei := time.FixedZone("CST", 8*3600)
	for in, want := range map[string]string{
		"2026-05-18T00:30:00Z":       "2026-05-18 08:30:00",
		"2026-05-18T08:30:00+08:00":  "2026-05-18 08:30:00",
		"2026-05-18T08:30:00.25":     "2026-05-18 08:30:00.25",
		"2026-05-18 08:30:00":        "2026-05-18 08:30:00",
		"2026-05-17T17:00:00.5-7:00": "",
		"yesterday":                  "",
	} {
		r := valid()
		r.AccessTime = in
		err := r.Normalize(taipei)
		if want == "" {
			if err == nil {
				t.Errorf("%q accepted", in)
			}
			continue
		}
		if err != nil || r.AccessTime != want || r.Direction != "IN" {
			t.Errorf("%q → %q %q (%v)", in, r.AccessTime, r.Direction, err)
		}
		again := r
		if err := again.Normalize(taipei); err != nil || again != r {
			t.Errorf("not idempotent: %+v vs %+v (%v)", again, r, err)
		}
	}
}

func TestNormalizeRejects(t *testing.T) {
	for name, mutate := range map[string]func(*CheckInRequest){
		"employee":  func(r *CheckInRequest) { r.EmployeeID = "1234" },
		"event":     func(r *CheckInRequest) { r.EventID = "x" },
		"direction": func(r *CheckInRequest) { r.Direction = "sideways" },
		"gate":      func(r *CheckInRequest) { r.GateName = strings.Repeat("長", 101) },
		"nul":       func(r *CheckInRequest) { r.GateType = "a\x00b" },
	} {
		r := valid()
		mutate(&r)
		if r.Normalize(time.UTC) == nil {
			t.Errorf("%s: invalid record accepted", name)
		}
	}
}
