package public

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Organization struct {
	ID          uuid.UUID      `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"type:varchar(100);not null" json:"name"`
	Email       string         `gorm:"uniqueIndex;not null" json:"email"`
	Phone       string         `json:"phone"`
	Address     string         `json:"address"`
	Schema      string         `gorm:"uniqueIndex;not null" json:"schema"` // e.g. tenant_acme
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"autoDeleteTime" json:"deleted_at"`
	CreatedById *uuid.UUID     `gorm:"type:uuid;index" json:"-"`
	UpdatedById *uuid.UUID     `gorm:"type:uuid;index" json:"-"`
	DeletedById *uuid.UUID     `gorm:"type:uuid;index" json:"-"`

	CreatedBy *Admin `gorm:"foreignKey:CreatedById;references:ID" json:"created_by,omitempty"`
	UpdatedBy *Admin `gorm:"foreignKey:UpdatedById;references:ID" json:"updated_by,omitempty"`
	DeletedBy *Admin `gorm:"foreignKey:DeletedById;references:ID" json:"deleted_by,omitempty"`
}
