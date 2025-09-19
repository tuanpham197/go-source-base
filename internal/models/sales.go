package models

import "time"

type Estimation struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Code string `gorm:"uniqueIndex" json:"code"`
	Project string `json:"project"`
	ManMonth float64 `json:"manMonth"`
	Duration string `json:"duration"`
	CostUSD int64 `json:"costUSD"`
	MarginPct int `json:"marginPct"`
	Status string `json:"status"` // Draft -> Submitted -> Approved|Rejected
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Quotation struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Code string `gorm:"uniqueIndex" json:"code"`
	Project string `json:"project"`
	Amount int64 `json:"amount"`
	Status string `json:"status"` // Draft -> Sent -> Accepted|Rejected
	CreatedAt time.Time
	UpdatedAt time.Time
}

type PurchaseOrder struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Code string `gorm:"uniqueIndex" json:"code"`
	Quotation string `json:"quotation"`
	Project string `json:"project"`
	PODate string `json:"poDate"`
	Status string `json:"status"` // Pending Sign -> Signed|Canceled
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Attachment struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Parent string `json:"parent"`
	ParentID string `json:"parentId"`
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	Size int64 `json:"size"`
	Path string `json:"path"`
	CreatedAt time.Time
}

type EmailTemplate struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Kind string `json:"kind"` // estimation|quotation|po
	Subject string `json:"subject"`
	Body string `json:"body"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Employee struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	RateUSD int `json:"rateUSD"`
	SalaryVND int64 `json:"salaryVND"`
	Email string `json:"email"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AuditLog struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Actor string `json:"actor"`
	Action string `json:"action"`
	Entity string `json:"entity"`
	EntityID string `json:"entityId"`
	Data string `json:"data"`
	CreatedAt time.Time
}
