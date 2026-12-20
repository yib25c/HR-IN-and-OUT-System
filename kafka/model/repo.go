package model

import (
	"errors"

	"github.com/4040www/NativeCloud_HR/kafka/internal/db"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm/clause"
)

// InsertCheckInBatch 用一條多列 INSERT 寫入整批紀錄；已存在的 access_id 直接略過（冪等）。
func InsertCheckInBatch(records []CheckInRequest) error {
	if len(records) == 0 {
		return nil
	}
	return db.GetDB().
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(records, len(records)).Error
}

// InsertCheckIn 寫入單筆紀錄，批次失敗時用來找出是哪一筆資料有問題。
func InsertCheckIn(record *CheckInRequest) error {
	return db.GetDB().Clauses(clause.OnConflict{DoNothing: true}).Create(record).Error
}

// IsDataError 判斷錯誤是不是資料本身的問題（格式錯誤、違反外鍵等），
// 這類錯誤重試也不會成功；其餘錯誤（連線中斷、逾時）視為暫時性錯誤，應重試。
func IsDataError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || len(pgErr.Code) < 2 {
		return false
	}
	switch pgErr.Code[:2] {
	case "22", // data exception，例如時間格式錯誤
		"23": // integrity constraint violation，例如 employee_id 不存在
		return true
	}
	return false
}
