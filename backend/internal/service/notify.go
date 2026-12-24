package service

import (
	"fmt"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/model"
	"github.com/4040www/NativeCloud_HR/internal/repository"
)

// FindProblematicEmployees 列出主管管轄範圍內，本月遲到或加班超過標準的員工。
func FindProblematicEmployees(manager *model.Employee) ([]model.ProblemEmployee, error) {
	start, end := monthRange(time.Now())
	days, err := repository.GetDailyAttendance(repository.ScopeSubtree(manager.OrganizationID), start, end)
	if err != nil {
		return nil, err
	}
	return findProblems(days), nil
}

func findProblems(days []model.DailyAttendance) []model.ProblemEmployee {
	var result []model.ProblemEmployee
	grouped := groupByEmployee(days)
	seen := map[string]bool{}
	for _, d := range days { // 依查詢順序輸出，結果才會固定
		if seen[d.EmployeeID] {
			continue
		}
		seen[d.EmployeeID] = true

		late, overtime := monthlyTotals(grouped[d.EmployeeID])
		var problems []string
		if late >= monthlyLateLimit {
			problems = append(problems, "TooManyLate")
		}
		if overtime > monthlyOTLimit {
			problems = append(problems, "OvertimeExceeded")
		}
		if len(problems) > 0 {
			result = append(result, model.ProblemEmployee{EmployeeID: d.EmployeeID, Problems: problems})
		}
	}
	return result
}

func monthlyTotals(days []model.DailyAttendance) (late int, overtime float64) {
	for _, d := range days {
		if isLate(d) {
			late++
		}
		overtime += overtimeHours(d)
	}
	return late, overtime
}

func thisMonthTotals(employeeID string) (int, float64, error) {
	start, end := monthRange(time.Now())
	days, err := repository.GetDailyAttendance(repository.ScopeEmployee(employeeID), start, end)
	late, overtime := monthlyTotals(days)
	return late, overtime, err
}

func NotifyManagerLate(employeeID string) (string, error) {
	late, _, err := thisMonthTotals(employeeID)
	if err != nil {
		return "", err
	}
	if late >= monthlyLateLimit {
		return fmt.Sprintf("員工 %s 本月已遲到 %d 次，請主管關注。", employeeID, late), nil
	}
	return fmt.Sprintf("員工 %s 本月遲到次數為 %d 次，尚無需警告。", employeeID, late), nil
}

func NotifyHROvertime(employeeID string) (string, error) {
	_, overtime, err := thisMonthTotals(employeeID)
	if err != nil {
		return "", err
	}
	if overtime > monthlyOTLimit {
		return fmt.Sprintf("員工 %s 本月加班時數為 %.1f 小時，請 HR 檢查。", employeeID, overtime), nil
	}
	return fmt.Sprintf("員工 %s 本月加班時數為 %.1f 小時，尚無需警告。", employeeID, overtime), nil
}
