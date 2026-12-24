package repository

import (
	"strings"
	"time"

	"github.com/4040www/NativeCloud_HR/internal/db"
	"github.com/4040www/NativeCloud_HR/internal/model"
	"gorm.io/gorm"
)

// Scope 是查詢的員工範圍，只能由下面三個函式建立；零值不會選到任何人。
type Scope struct {
	where string
	arg   string
}

func ScopeEmployee(id string) Scope { return Scope{"e.employee_id = ?", id} }

func ScopeDepartment(orgID string) Scope { return Scope{"e.organization_id = ?", orgID} }

// ScopeSubtree 是某部門與底下所有部門。空字串會變成 LIKE '%'（全公司），所以明確排除。
func ScopeSubtree(orgID string) Scope {
	if orgID == "" {
		return Scope{}
	}
	return Scope{"e.organization_id LIKE ?", likePrefix(orgID)}
}

func (s Scope) apply(q *gorm.DB) *gorm.DB {
	if s.where == "" {
		return q.Where("FALSE")
	}
	return q.Where(s.where, s.arg)
}

func likePrefix(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

func GetEmployees(scope Scope) ([]model.Employee, error) {
	var emps []model.Employee
	err := scope.apply(db.GetDB().Table("employee AS e").
		Select("e.employee_id, e.first_name, e.last_name, e.organization_id")).
		Order("e.employee_id").Find(&emps).Error
	return emps, err
}

// GetDailyAttendance 用一條查詢算出範圍內每人每天的最早進場與最晚離場，區間為 [start, end)。
// 只計入通行成功的紀錄；方向不分大小寫（舊資料有 "in" / "out"）。
func GetDailyAttendance(scope Scope, start, end time.Time) ([]model.DailyAttendance, error) {
	var days []model.DailyAttendance
	err := scope.apply(db.GetDB().Table("access_log AS a").
		Joins("JOIN employee e ON e.employee_id = a.employee_id").
		Select(`a.employee_id,
			a.access_time::date AS day,
			MIN(a.access_time) FILTER (WHERE UPPER(a.direction) = 'IN') AS first_in,
			MAX(a.access_time) FILTER (WHERE UPPER(a.direction) = 'OUT') AS last_out,
			COALESCE((ARRAY_AGG(a.gate_name ORDER BY a.access_time) FILTER (WHERE UPPER(a.direction) = 'IN'))[1], '') AS in_gate,
			COALESCE((ARRAY_AGG(a.gate_name ORDER BY a.access_time DESC) FILTER (WHERE UPPER(a.direction) = 'OUT'))[1], '') AS out_gate`)).
		Where("a.access_time >= ? AND a.access_time < ?", start, end).
		Where("LOWER(a.access_result) IN ('admitted', 'success')").
		Where("UPPER(a.direction) IN ('IN', 'OUT')").
		Group("a.employee_id, a.access_time::date").
		Order("day DESC, a.employee_id").
		Scan(&days).Error
	return days, err
}

// GetDepartmentNames 回傳部門與底下所有部門的名稱。
func GetDepartmentNames(orgID string) ([]string, error) {
	names := []string{}
	if orgID == "" {
		return names, nil
	}
	err := db.GetDB().Table("organization").
		Where("organization_id LIKE ?", likePrefix(orgID)).
		Order("organization_id").Pluck("name", &names).Error
	return names, err
}
