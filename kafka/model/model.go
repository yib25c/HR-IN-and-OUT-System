package model

type CheckInRequest struct {
	// AccessID 由 consumer 依 Kafka 的 topic/partition/offset 產生，同一則訊息重送時 ID 相同，
	// 搭配 ON CONFLICT DO NOTHING 讓重複消費不會寫出重複紀錄。不從 HTTP 請求讀取。
	AccessID     string `json:"-" gorm:"column:access_id;primaryKey"`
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
