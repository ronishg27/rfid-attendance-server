package public

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID          uuid.UUID  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name        string     `gorm:"uniqueIndex;not null" json:"name"`
	Email       string     `gorm:"uniqueIndex;not null" json:"email"`
	Phone       string     `json:"phone"`
	Address     string     `json:"address"`
	Schema      string     `gorm:"uniqueIndex;not null" json:"schema"` // e.g. tenant_acme
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   time.Time  `gorm:"autoDeleteTime" json:"deleted_at"`
	CreatedById *uuid.UUID `json:"-"` // user ID of the creator
	UpdatedById *uuid.UUID `json:"-"` // user ID of the updater
	DeletedById *uuid.UUID `json:"-"` // user ID of the deleter

	CreatedBy Admin `json:"created_by"`
	UpdatedBy Admin `json:"updated_by"`
	DeletedBy Admin `json:"deleted_by"`
}
