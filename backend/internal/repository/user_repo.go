package repository

import (
	"errors"

	"github.com/4040www/NativeCloud_HR/internal/db"
	"github.com/4040www/NativeCloud_HR/internal/model"
	"gorm.io/gorm"
)

// GetEmployeesByEmail 不分大小寫比對。舊資料可能有重複 email（套用 migration 後就不會再有），所以回傳全部。
func GetEmployeesByEmail(email string) ([]model.Employee, error) {
	var emps []model.Employee
	err := db.GetDB().Where("LOWER(email) = LOWER(?)", email).Limit(5).Find(&emps).Error
	return emps, err
}

// GetEmployeeByID 找不到時回傳 nil, nil。
func GetEmployeeByID(id string) (*model.Employee, error) {
	var emp model.Employee
	err := db.GetDB().Where("employee_id = ?", id).First(&emp).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &emp, nil
}

// ReplacePassword 只在密碼仍是 old 時更新，避免蓋掉同時間的變更。
func ReplacePassword(employeeID, old, hash string) error {
	return db.GetDB().Model(&model.Employee{}).
		Where("employee_id = ? AND password = ?", employeeID, old).
		Update("password", hash).Error
}
