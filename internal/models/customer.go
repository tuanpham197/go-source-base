package models

import "time"

type Customer struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Name string `json:"name"`
	Rep string `json:"rep"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Address string `json:"address"`
	TaxCode string `json:"taxCode"`
	Tags string `json:"tags"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
