package service

import (
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
)

// 出勤規則集中在這裡，所有報表與通知共用，避免各處算法不一致。
const (
	dateLayout       = "2006-01-02"
	standardHours    = 8.0
	lateHour         = 8
	lateMinute       = 30
	warningDayHours  = 10.0 // 單日達 10 小時，累計 2 天為 Warning
	alertDayHours    = 12.0 // 單日達 12 小時即為 Alert
	monthlyLateLimit = 4    // 每月遲到達 4 次
	monthlyOTLimit   = 46.0 // 每月加班超過 46 小時

	statusOnTime   = "On Time"
	statusLate     = "Late"
	statusAbnormal = "Abnormal" // 只有進或只有出
	statusDayOff   = "Day Off"
)

// isLate：08:30 整分以內都算準時。access_time 存的是當地時間，直接看時與分即可。
func isLate(d model.DailyAttendance) bool {
	if d.FirstIn == nil {
		return false
	}
	h, m := d.FirstIn.Hour(), d.FirstIn.Minute()
	return h > lateHour || (h == lateHour && m > lateMinute)
}

func workHours(d model.DailyAttendance) float64 {
	if d.FirstIn == nil || d.LastOut == nil || d.LastOut.Before(*d.FirstIn) {
		return 0
	}
	return d.LastOut.Sub(*d.FirstIn).Hours()
}

func overtimeHours(d model.DailyAttendance) float64 {
	return max(0, workHours(d)-standardHours)
}

func dayStatus(d model.DailyAttendance) string {
	switch {
	case d.FirstIn == nil && d.LastOut == nil:
		return statusDayOff
	case d.FirstIn == nil || d.LastOut == nil:
		return statusAbnormal
	case isLate(d):
		return statusLate
	default:
		return statusOnTime
	}
}

func summarizeTeam(days []model.DailyAttendance) model.TeamReport {
	var r model.TeamReport
	otPeople := map[string]bool{}
	for _, d := range days {
		r.TotalWorkHours += workHours(d)
		if ot := overtimeHours(d); ot > 0 {
			r.TotalOTHours += ot
			otPeople[d.EmployeeID] = true
		}
	}
	r.OTHeadcounts = len(otPeople)
	if r.OTHeadcounts > 0 {
		r.OTHoursPerson = r.TotalOTHours / float64(r.OTHeadcounts)
	}
	return r
}

func monthRange(t time.Time) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	return start, start.AddDate(0, 1, 0)
}

// weekRange 回傳 t 所在那一週（週一到週日）的 [週一, 下週一)。
func weekRange(t time.Time) (time.Time, time.Time) {
	sinceMonday := (int(t.Weekday()) + 6) % 7 // Go 的週日是 0，要當成一週的最後一天
	start := time.Date(t.Year(), t.Month(), t.Day()-sinceMonday, 0, 0, 0, 0, t.Location())
	return start, start.AddDate(0, 0, 7)
}

func formatClock(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("15:04")
}
