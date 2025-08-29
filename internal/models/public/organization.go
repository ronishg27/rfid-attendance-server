package public

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Organization struct {
	ID          uuid.UUID      `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Email       string         `gorm:"uniqueIndex;not null" json:"email"`
	Phone       string         `json:"phone"`
	Address     string         `json:"address"`
	Schema      string         `gorm:"uniqueIndex;not null" json:"schema"` // e.g. tenant_acme
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"autoDeleteTime" json:"deleted_at"`
	CreatedById *uuid.UUID     `json:"-" gorm:"index;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	UpdatedById *uuid.UUID     `json:"-" gorm:"index;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`
	DeletedById *uuid.UUID     `json:"-" gorm:"index;constraint:OnUpdate:CASCADE,OnDelete:SET NULL"`

	CreatedBy Admin `json:"created_by,omitempty"`
	UpdatedBy Admin `json:"updated_by,omitempty"`
	DeletedBy Admin `json:"deleted_by,omitempty"`
}
