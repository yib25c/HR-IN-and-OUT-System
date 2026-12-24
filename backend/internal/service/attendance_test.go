package service

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
)

func at(s string) *time.Time {
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		panic(err)
	}
	return &t
}

func day(emp, date, in, out string) model.DailyAttendance {
	d := model.DailyAttendance{EmployeeID: emp, Day: *at(date + " 00:00:00")}
	if in != "" {
		d.FirstIn = at(date + " " + in)
	}
	if out != "" {
		d.LastOut = at(date + " " + out)
	}
	return d
}

func TestDayStatus(t *testing.T) {
	for _, tc := range []struct{ in, out, want string }{
		{"08:30:59", "17:00:00", statusOnTime},
		{"08:31:00", "17:00:00", statusLate},
		{"09:00:00", "17:00:00", statusLate},
		{"08:00:00", "", statusAbnormal},
		{"", "17:00:00", statusAbnormal},
		{"", "", statusDayOff},
	} {
		if got := dayStatus(day("a", "2026-11-02", tc.in, tc.out)); got != tc.want {
			t.Errorf("in=%q out=%q: got %s, want %s", tc.in, tc.out, got, tc.want)
		}
	}
}

// 工時要逐日加總，不是整段期間的頭尾相減。
func TestSummarizeTeamAddsDays(t *testing.T) {
	r := summarizeTeam([]model.DailyAttendance{
		day("a", "2026-11-02", "08:00:00", "17:00:00"), // 9
		day("a", "2026-11-03", "08:00:00", "19:00:00"), // 11
		day("b", "2026-11-02", "08:00:00", "15:00:00"), // 7
		day("b", "2026-11-03", "17:00:00", "08:00:00"), // 順序顛倒 → 0
	})
	want := model.TeamReport{TotalWorkHours: 27, TotalOTHours: 4, OTHoursPerson: 4, OTHeadcounts: 1}
	if r != want {
		t.Fatalf("got %+v, want %+v", r, want)
	}
	if empty := summarizeTeam(nil); math.IsNaN(empty.OTHoursPerson) {
		t.Fatal("empty team divides by zero")
	}
}

func TestAlertsAndProblems(t *testing.T) {
	var days []model.DailyAttendance
	for _, d := range []string{"02", "03", "04", "05"} {
		days = append(days, day("late", "2026-11-"+d, "09:00:00", "17:00:00"))
	}
	days = append(days,
		day("long", "2026-11-02", "08:00:00", "20:00:00"), // 12 小時 → Alert
		day("warn", "2026-11-02", "08:00:00", "18:00:00"),
		day("warn", "2026-11-03", "08:00:00", "18:00:00"),
		day("once", "2026-11-03", "08:00:00", "18:00:00"),
	)
	employees := []model.Employee{{EmployeeID: "late"}, {EmployeeID: "long"}, {EmployeeID: "warn"}, {EmployeeID: "once"}}
	alerts := buildAlerts(employees, days)
	if len(alerts) != 2 || alerts[0].Status != "Alert" || alerts[1].Status != "Warning" {
		t.Fatalf("alerts = %+v", alerts)
	}
	problems := findProblems(days)
	if len(problems) != 1 || problems[0].EmployeeID != "late" || problems[0].Problems[0] != "TooManyLate" {
		t.Fatalf("problems = %+v", problems)
	}
}

func TestPeriods(t *testing.T) {
	for _, tc := range []struct{ day, monday string }{
		{"2026-12-20", "2026-12-14"}, // 週日屬於前一個週一開始的那週
		{"2026-12-21", "2026-12-21"},
		{"2026-12-25", "2026-12-21"},
	} {
		start, end := weekRange(*at(tc.day + " 12:00:00"))
		if start.Format(dateLayout) != tc.monday || end.Sub(start) != 7*24*time.Hour {
			t.Errorf("%s: %s ~ %s", tc.day, start, end)
		}
	}
	start, _ := monthRange(*at("2026-03-31 12:00:00"))
	if prev := start.AddDate(0, -1, 0).Format("2006-01"); prev != "2026-02" {
		t.Errorf("month before 2026-03-31 = %s", prev)
	}
}

func TestExports(t *testing.T) {
	rows := []model.DepartmentAttendance{{Date: "2026-11-02", EmployeeID: "00000000-0000-0000-0000-00000000000a", Name: `=HYPERLINK("x")`}}
	csv, err := RenderCSV(rows)
	if err != nil || !strings.Contains(string(csv), `'=HYPERLINK`) {
		t.Fatalf("formula not escaped: %s %v", csv, err)
	}
	pdf, err := RenderPDF(rows)
	if err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("bad pdf: %v", err)
	}
	total := 0.0
	for _, c := range exportColumns {
		total += c.width
	}
	if total > 277 { // A4 橫向 297mm 扣掉左右邊界
		t.Fatalf("PDF columns overflow the page: %.0fmm", total)
	}
}

func TestManagerScope(t *testing.T) {
	manager := model.Employee{EmployeeID: "m", IsManager: true, OrganizationID: "L11"}
	staff := model.Employee{EmployeeID: "s", OrganizationID: "L11"}
	noOrg := model.Employee{EmployeeID: "x", IsManager: true}
	if !manager.ManagesDepartment("L11") || !manager.ManagesDepartment("L110") {
		t.Error("manager should see own subtree")
	}
	if manager.ManagesDepartment("L1") || manager.ManagesDepartment("L120") {
		t.Error("manager must not see other departments")
	}
	if staff.ManagesDepartment("L11") || noOrg.ManagesDepartment("L1") {
		t.Error("non-managers and managers without a department must see nothing")
	}
}
