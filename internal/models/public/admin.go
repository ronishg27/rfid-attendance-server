package public

import (
	"time"

	"github.com/google/uuid"
)

type AdminLevel string

const (
	OrgAdmin AdminLevel = "org_admin"
	SysAdmin AdminLevel = "sys_admin"
)

type Admin struct {
	ID             uuid.UUID  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name           string     `gorm:"not null" json:"name"`
	Email          string     `gorm:"uniqueIndex;not null" json:"email"`
	Password       string     `gorm:"not null" json:"-"`
	OrganizationID *uuid.UUID `gorm:"" json:"organization_id"`

	Role      AdminLevel `gorm:"not null" json:"role"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"autoUpdateTime" json:"deleted_at"`

	CreatedByID *uuid.UUID `json:"-"`
	UpdatedByID *uuid.UUID `json:"-"`
	DeletedByID *uuid.UUID `json:"-"`
}
