package tenant

import (
	"time"

	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

type Member struct {
	ID         string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name       string `json:"name" binding:"required"`
	Email      string `gorm:"uniqueIndex;not null" json:"email" binding:"required,email"`
	RFIDUID    string `gorm:"uniqueIndex;not null" json:"rfid_uid" binding:"required"`
	Phone      string `json:"phone"`
	Role       string `json:"role"`
	IsActive   bool   `gorm:"default:true" json:"is_active"`
	Department string `json:"department"`
	Status     string `gorm:"default:active" json:"status"`

	ExpectedCheckIn  string `json:"expected_checkin"`  // "09:00"
	ExpectedCheckOut string `json:"expected_checkout"` // "17:00"

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt time.Time `gorm:"autoDeleteTime" json:"deleted_at"`

	CreatedByID string `gorm:"not null; " json:"-"`
	UpdatedByID string `gorm:"not null; " json:"-"`
	DeletedByID string `gorm:"not null; " json:"-"`

	CreatedBy public.Admin `json:"created_by"`
	UpdatedBy public.Admin `json:"updated_by"`
	DeletedBy public.Admin `json:"deleted_by"`
}
