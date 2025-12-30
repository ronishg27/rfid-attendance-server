package tenant

import (
	"time"

	"github.com/google/uuid"
)

type Member struct {
	ID         uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name       string    `json:"name" `
	Email      string    `gorm:"uniqueIndex;not null" json:"email"`
	RFIDUID    string    `gorm:"uniqueIndex;not null" json:"rfid_uid"`
	Phone      string    `json:"phone"`
	Role       string    `json:"role"`
	IsActive   bool      `gorm:"default:true" json:"is_active"`
	Department string    `json:"department"`
	Status     string    `gorm:"default:active" json:"status"`

	OrganizationId uuid.UUID `gorm:"type:uuid;index" json:"organization_id"`

	ExpectedCheckIn  string `json:"expected_checkin"`  // "09:00"
	ExpectedCheckOut string `json:"expected_checkout"` // "17:00"

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt time.Time `gorm:"autoDeleteTime" json:"deleted_at"`

	CreatedById *uuid.UUID `gorm:"type:uuid;index" json:"created_by_id,omitempty"`
	UpdatedById *uuid.UUID `gorm:"type:uuid;index" json:"updated_by_id,omitempty"`
	DeletedById *uuid.UUID `gorm:"type:uuid;index" json:"deleted_by_id,omitempty"`

	// CreatedBy *public.Admin `gorm:"foreignKey:CreatedById;references:ID" json:"created_by,omitempty"`
	// UpdatedBy *public.Admin `gorm:"foreignKey:UpdatedById;references:ID" json:"updated_by,omitempty"`
	// DeletedBy *public.Admin `gorm:"foreignKey:DeletedById;references:ID" json:"deleted_by,omitempty"`
}
