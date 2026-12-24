package model

import "strings"

type Employee struct {
	EmployeeID     string `gorm:"primaryKey"`
	FirstName      string
	LastName       string
	IsManager      bool
	Password       string `json:"-"` // 絕不輸出到 API 回應
	Email          string
	OrganizationID string
}

// 顯式指定 GORM 使用 "Employee" 這個資料表
func (Employee) TableName() string {
	return "employee"
}

func (e Employee) FullName() string {
	return e.FirstName + " " + e.LastName
}

// ManagesDepartment：主管可以看自己的部門與底下所有部門。
// 部門代碼是階層式的，例如 L1 底下有 L10、L11，L11 底下有 L110、L111。
func (e Employee) ManagesDepartment(orgID string) bool {
	return e.IsManager && e.OrganizationID != "" && strings.HasPrefix(orgID, e.OrganizationID)
}

// CanView：本人，或管理該員工所屬部門的主管。
func (e Employee) CanView(target *Employee) bool {
	return e.EmployeeID == target.EmployeeID || e.ManagesDepartment(target.OrganizationID)
}
