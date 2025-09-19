package models

import (
	"time"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID string `gorm:"primaryKey;size:36" json:"id"`
	Email string `gorm:"uniqueIndex" json:"email"`
	Password string `json:"-"`
	Role string `json:"role"`
	FullName string `json:"fullName"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (u *User) SetPassword(raw string) error { b, e := bcrypt.GenerateFromPassword([]byte(raw), 12); if e!=nil { return e }; u.Password=string(b); return nil }
func (u *User) CheckPassword(raw string) bool { return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(raw))==nil }

func EnsureSeed(db *gorm.DB) error {
	var cnt int64; db.Model(&User{}).Count(&cnt)
	if cnt==0 {
		admin := &User{ID: NewID(), Email:"admin@z-soft.com.vn", Role:"Admin", FullName:"Z‑SOFT Admin"}; _ = admin.SetPassword("admin123"); if err := db.Create(admin).Error; err != nil { return err }
		user := &User{ID: NewID(), Email:"user@z-soft.com.vn", Role:"Employee", FullName:"Z‑SOFT User"}; _ = user.SetPassword("user123"); if err := db.Create(user).Error; err != nil { return err }
	}
	return nil
}
