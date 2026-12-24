package model

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type CheckInRequest struct {
	// AccessID 是資料庫主鍵，由 consumer 填入：設備有提供 event_id 就用它，否則依 Kafka 的
	// topic/partition/offset 產生。搭配 ON CONFLICT DO NOTHING，同一事件不會寫出重複紀錄。
	AccessID string `json:"-" gorm:"column:access_id;primaryKey"`
	// EventID 選填：設備為每次刷卡產生的 UUID，逾時重送時沿用同一個，就不會重複打卡。
	EventID      string `json:"event_id,omitempty" gorm:"-"`
	EmployeeID   string `json:"employee_id" binding:"required"`
	AccessTime   string `json:"access_time" binding:"required"`
	Direction    string `json:"direction" binding:"required"`
	GateType     string `json:"gate_type" binding:"required"`
	GateName     string `json:"gate_name" binding:"required"`
	AccessResult string `json:"access_result" binding:"required"`
}

func (CheckInRequest) TableName() string {
	return "access_log"
}

const storedTimeLayout = "2006-01-02 15:04:05.999999"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// Normalize 驗證內容並統一格式：方向轉成大寫、時間轉成 loc 的當地時間。可重複套用，結果不變。
func (r *CheckInRequest) Normalize(loc *time.Location) error {
	if !uuidPattern.MatchString(r.EmployeeID) {
		return errors.New("employee_id must be a UUID")
	}
	if r.EventID != "" && !uuidPattern.MatchString(r.EventID) {
		return errors.New("event_id must be a UUID")
	}

	r.Direction = strings.ToUpper(strings.TrimSpace(r.Direction))
	if r.Direction != "IN" && r.Direction != "OUT" {
		return errors.New("direction must be IN or OUT")
	}

	t, err := parseTime(r.AccessTime, loc)
	if err != nil {
		return err
	}
	r.AccessTime = t.Format(storedTimeLayout)

	for _, f := range []struct {
		name, value string
		max         int // 對應資料表的 VARCHAR 長度
	}{
		{"gate_type", r.GateType, 50},
		{"gate_name", r.GateName, 100},
		{"access_result", r.AccessResult, 50},
	} {
		if f.value == "" || utf8.RuneCountInString(f.value) > f.max || strings.ContainsRune(f.value, 0) {
			return fmt.Errorf("%s must be 1-%d characters", f.name, f.max)
		}
	}
	return nil
}

// parseTime：有時區資訊（Z、+08:00）就換算成當地時間；沒有的視為已經是當地時間。
func parseTime(s string, loc *time.Location) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.In(loc), nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("access_time must be RFC 3339, e.g. 2026-01-02T08:30:00+08:00")
}
