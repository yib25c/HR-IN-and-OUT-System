// model/report_model.go
package model

import "time"

// DailyAttendance 是一位員工一天的出勤：當天最早的進場與最晚的離場。
type DailyAttendance struct {
	EmployeeID string
	Day        time.Time
	FirstIn    *time.Time
	LastOut    *time.Time
	InGate     string
	OutGate    string
}

type AttendanceSummary struct {
	Date         string `json:"date"`
	Name         string `json:"name"`
	ClockInTime  string `json:"clock_in_time"`
	ClockOutTime string `json:"clock_out_time"`
	ClockInGate  string `json:"clock_in_gate"`
	ClockOutGate string `json:"clock_out_gate"`
	Status       string `json:"status"`
}

// DepartmentAttendance 是部門出勤表的一列（JSON 欄位名稱沿用前端既有格式）。
type DepartmentAttendance struct {
	Date         string `json:"date"`
	EmployeeID   string `json:"employeeID"`
	Name         string `json:"name"`
	ClockInTime  string `json:"ClockInTime"`
	ClockOutTime string `json:"ClockOutTime"`
	ClockInGate  string `json:"ClockInGate"`
	ClockOutGate string `json:"ClockOutGate"`
	Status       string `json:"status"`
}

type TeamReport struct {
	TotalWorkHours float64 // 每人每日工時加總
	TotalOTHours   float64 // 每人每日超過 8 小時的部分加總
	OTHoursPerson  float64 // 每位加班者的平均加班時數
	OTHeadcounts   int     // 有加班的人數
}

type OvertimeAlert struct {
	EmployeeID string
	Name       string
	OTCounts   int
	OTHours    float64
	Status     string `json:"status"`
}

type ProblemEmployee struct {
	EmployeeID string   `json:"employee_id"`
	Problems   []string `json:"problems"`
}
