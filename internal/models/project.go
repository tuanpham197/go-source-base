package models

import "time"

type Project struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Name string `gorm:"index" json:"name"`
	Customer string `json:"customer"`
	Status string `json:"status"`
	BudgetUSD int64 `json:"budgetUSD"`
	PM string `json:"pm"`
	StartDate string `json:"startDate"`
	EndDate string `json:"endDate"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Shares []CommissionShare `json:"shares"`
}

type CommissionShare struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	ProjectID string `gorm:"index" json:"projectId"`
	UserName string `json:"user"`
	Percent int `json:"percent"`
}
