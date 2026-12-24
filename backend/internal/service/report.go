// report_service.go
package service

import (
	"bytes"
	"encoding/csv"
	"strings"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/repository"
	"github.com/jung-kurt/gofpdf"
)

// GetTodayAttendanceSummary 今天沒有紀錄時回傳 nil。
func GetTodayAttendanceSummary(emp *model.Employee) (*model.AttendanceSummary, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	list, err := GetEmployeeAttendance(emp, start, start.AddDate(0, 0, 1))
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0], nil
}

// GetEmployeeAttendance 查個人出勤，區間為 [start, end)，日期由新到舊，只列出有紀錄的日子。
func GetEmployeeAttendance(emp *model.Employee, start, end time.Time) ([]model.AttendanceSummary, error) {
	days, err := repository.GetDailyAttendance(repository.ScopeEmployee(emp.EmployeeID), start, end)
	if err != nil {
		return nil, err
	}
	results := make([]model.AttendanceSummary, 0, len(days))
	for _, d := range days {
		results = append(results, model.AttendanceSummary{
			Date:         d.Day.Format(dateLayout),
			Name:         emp.FullName(),
			ClockInTime:  formatClock(d.FirstIn),
			ClockOutTime: formatClock(d.LastOut),
			ClockInGate:  d.InGate,
			ClockOutGate: d.OutGate,
			Status:       dayStatus(d),
		})
	}
	return results, nil
}

func GetTeamReport(department string, start, end time.Time) (model.TeamReport, error) {
	days, err := repository.GetDailyAttendance(repository.ScopeDepartment(department), start, end)
	return summarizeTeam(days), err
}

// GetMonthlyTeamReports 回傳最近 n 個月，由新到舊。
func GetMonthlyTeamReports(department string, n int) ([]model.TeamReport, error) {
	thisMonth, _ := monthRange(time.Now())
	return teamReports(n, department, func(i int) (time.Time, time.Time) {
		return monthRange(thisMonth.AddDate(0, -i, 0)) // 從 1 號往前推，月底才不會跳月
	})
}

// GetWeeklyTeamReports 回傳最近 n 週（週一到週日），由新到舊。
func GetWeeklyTeamReports(department string, n int) ([]model.TeamReport, error) {
	thisWeek, _ := weekRange(time.Now())
	return teamReports(n, department, func(i int) (time.Time, time.Time) {
		return weekRange(thisWeek.AddDate(0, 0, -7*i))
	})
}

func teamReports(n int, department string, period func(i int) (time.Time, time.Time)) ([]model.TeamReport, error) {
	reports := make([]model.TeamReport, 0, n)
	for i := 0; i < n; i++ {
		start, end := period(i)
		report, err := GetTeamReport(department, start, end)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, nil
}

// GenerateAlertList 列出主管管轄範圍內工時過長的員工。
func GenerateAlertList(manager *model.Employee, start, end time.Time) ([]model.OvertimeAlert, error) {
	scope := repository.ScopeSubtree(manager.OrganizationID)
	employees, err := repository.GetEmployees(scope)
	if err != nil {
		return nil, err
	}
	days, err := repository.GetDailyAttendance(scope, start, end)
	if err != nil {
		return nil, err
	}
	return buildAlerts(employees, days), nil
}

func buildAlerts(employees []model.Employee, days []model.DailyAttendance) []model.OvertimeAlert {
	byEmployee := groupByEmployee(days)
	alerts := []model.OvertimeAlert{}
	for _, e := range employees {
		alert := model.OvertimeAlert{EmployeeID: e.EmployeeID, Name: e.FullName()}
		warningDays, alertDays := 0, 0
		for _, d := range byEmployee[e.EmployeeID] {
			if ot := overtimeHours(d); ot > 0 {
				alert.OTCounts++
				alert.OTHours += ot
			}
			switch h := workHours(d); {
			case h >= alertDayHours:
				alertDays++
			case h >= warningDayHours:
				warningDays++
			}
		}
		switch {
		case alertDays >= 1:
			alert.Status = "Alert"
		case warningDays >= 2:
			alert.Status = "Warning"
		default:
			continue
		}
		alerts = append(alerts, alert)
	}
	return alerts
}

func groupByEmployee(days []model.DailyAttendance) map[string][]model.DailyAttendance {
	grouped := map[string][]model.DailyAttendance{}
	for _, d := range days {
		grouped[d.EmployeeID] = append(grouped[d.EmployeeID], d)
	}
	return grouped
}

// GetManagedDepartments 回傳主管可查看的部門名稱；非主管為空陣列。
func GetManagedDepartments(user *model.Employee) ([]string, error) {
	if !user.IsManager {
		return []string{}, nil
	}
	return repository.GetDepartmentNames(user.OrganizationID)
}

// GetDepartmentAttendance 列出部門每位員工在區間 [start, end) 內每一天的狀態，日期由新到舊。
func GetDepartmentAttendance(department string, start, end time.Time) ([]model.DepartmentAttendance, error) {
	scope := repository.ScopeDepartment(department)
	employees, err := repository.GetEmployees(scope)
	if err != nil {
		return nil, err
	}
	days, err := repository.GetDailyAttendance(scope, start, end)
	if err != nil {
		return nil, err
	}
	index := make(map[string]model.DailyAttendance, len(days))
	for _, d := range days {
		index[d.EmployeeID+d.Day.Format(dateLayout)] = d
	}

	rows := []model.DepartmentAttendance{}
	for day := end.AddDate(0, 0, -1); !day.Before(start); day = day.AddDate(0, 0, -1) {
		date := day.Format(dateLayout)
		for _, e := range employees {
			d := index[e.EmployeeID+date] // 沒有紀錄時是零值 → Day Off
			rows = append(rows, model.DepartmentAttendance{
				Date:         date,
				EmployeeID:   e.EmployeeID,
				Name:         e.FullName(),
				ClockInTime:  formatClock(d.FirstIn),
				ClockOutTime: formatClock(d.LastOut),
				ClockInGate:  d.InGate,
				ClockOutGate: d.OutGate,
				Status:       dayStatus(d),
			})
		}
	}
	return rows, nil
}

// ToExportRows 把個人出勤轉成匯出用的格式。
func ToExportRows(emp *model.Employee, list []model.AttendanceSummary) []model.DepartmentAttendance {
	rows := make([]model.DepartmentAttendance, 0, len(list))
	for _, s := range list {
		rows = append(rows, model.DepartmentAttendance{
			Date: s.Date, EmployeeID: emp.EmployeeID, Name: s.Name,
			ClockInTime: s.ClockInTime, ClockOutTime: s.ClockOutTime,
			ClockInGate: s.ClockInGate, ClockOutGate: s.ClockOutGate, Status: s.Status,
		})
	}
	return rows
}

var exportColumns = []struct {
	csv, pdf string
	width    float64 // PDF 欄寬（mm），合計為 A4 橫向可用寬度
}{
	{"date", "Date", 22},
	{"employee ID", "Employee ID", 72},
	{"name", "Name", 47},
	{"clock-in time", "Clock-in Time", 26},
	{"clock-in gate", "Clock-in Gate", 30},
	{"clock-out time", "Clock-out Time", 28},
	{"clock-out gate", "Clock-out Gate", 30},
	{"status", "Status", 22},
}

func exportCells(r model.DepartmentAttendance) []string {
	return []string{r.Date, r.EmployeeID, r.Name, r.ClockInTime, r.ClockInGate, r.ClockOutTime, r.ClockOutGate, r.Status}
}

func RenderCSV(rows []model.DepartmentAttendance) ([]byte, error) {
	var b bytes.Buffer
	w := csv.NewWriter(&b)
	header := make([]string, len(exportColumns))
	for i, c := range exportColumns {
		header[i] = c.csv
	}
	_ = w.Write(header)
	for _, r := range rows {
		cells := exportCells(r)
		for i := range cells {
			cells[i] = escapeFormula(cells[i])
		}
		_ = w.Write(cells)
	}
	w.Flush()
	return b.Bytes(), w.Error()
}

// escapeFormula 避免姓名或閘門名稱以 = + - @ 開頭時，被 Excel 當成公式執行。
func escapeFormula(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func RenderPDF(rows []model.DepartmentAttendance) ([]byte, error) {
	pdf := gofpdf.New("L", "mm", "A4", "")
	translate := pdf.UnicodeTranslatorFromDescriptor("")
	pdf.SetHeaderFunc(func() {
		pdf.SetFont("Arial", "B", 9)
		for _, c := range exportColumns {
			pdf.CellFormat(c.width, 8, c.pdf, "1", 0, "C", false, 0, "")
		}
		pdf.Ln(-1)
		pdf.SetFont("Arial", "", 9)
	})
	pdf.SetTitle("Attendance Summary", false)
	pdf.AddPage()
	for _, r := range rows {
		for i, cell := range exportCells(r) {
			pdf.CellFormat(exportColumns[i].width, 7, translate(cell), "1", 0, "C", false, 0, "")
		}
		pdf.Ln(-1)
	}
	var b bytes.Buffer
	err := pdf.Output(&b)
	return b.Bytes(), err
}
