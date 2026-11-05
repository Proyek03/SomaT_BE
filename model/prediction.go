package model

import "time"

type PredictionHistory struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint      `gorm:"not null;index" json:"user_id"`
	ImagePath      string    `gorm:"type:varchar(255);not null" json:"image_path"`
	Branch         string    `gorm:"type:varchar(20);not null" json:"branch"`
	OverallStatus  string    `gorm:"type:varchar(50);not null" json:"overall_status"`
	FinalDiagnosis *string   `gorm:"type:varchar(100)" json:"final_diagnosis"`
	NumRegions     int       `gorm:"default:0" json:"num_regions"`
	AcceptedCount  int       `gorm:"default:0" json:"accepted_count"`
	ReviewCount    int       `gorm:"default:0" json:"review_count"`
	InferenceTime  float64   `gorm:"type:decimal(6,3);default:0" json:"inference_time"`
	FullResult     string    `gorm:"type:json;not null" json:"full_result"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

func (PredictionHistory) TableName() string {
	return "prediction_history"
}
