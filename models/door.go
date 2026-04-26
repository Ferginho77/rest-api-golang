package models

type Door struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Pintu string `json:"pintu"`
	Status string `json:"status"`
}