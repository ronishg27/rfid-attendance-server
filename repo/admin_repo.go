package repo

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AdminRepository defines the interface for admin-related data operations.
// This allows us to swap implementations (e.g., for testing) easily.
type AdminRepository interface {
	CreateOrgAdmin(ctx context.Context, queries *db.Queries, orgUUID uuid.UUID, req OrgAdminCreateRequest) (*public.Admin, error)
	GetAdminByEmail(ctx context.Context, queries *db.Queries, email string) (*public.Admin, error)
	GetAdminByUUID(ctx context.Context, queries *db.Queries, id uuid.UUID) (*public.Admin, error)
	GetAllAdminsByOrgID(ctx context.Context, queries *db.Queries, orgID uuid.UUID) ([]*public.Admin, error)
}

// adminRepo is the concrete implementation that talks to the database.
type adminRepo struct{}

// NewAdminRepository creates a new instance of the admin repository.
func NewAdminRepository() AdminRepository {
	return &adminRepo{}
}

// OrgAdminCreateRequest is a struct that holds the data needed to create an admin.
// This is defined here in the repo layer, separating it from the HTTP request.
type OrgAdminCreateRequest struct {
	Name     string
	Email    string
	Password string
}

// CreateOrgAdmin implements the AdminRepository interface.
// This function contains the business logic that was previously in the handler.
func (r *adminRepo) CreateOrgAdmin(ctx context.Context, queries *db.Queries, orgUUID uuid.UUID, req OrgAdminCreateRequest) (*public.Admin, error) {
	var admin *public.Admin
	err := queries.DB.Transaction(func(tx *gorm.DB) error {
		q := db.NewQueries(tx)
		orgQ := q.Public.Organization

		// Find organization
		org, err := orgQ.WithContext(ctx).Where(orgQ.ID.Eq(orgUUID)).First()
		if err != nil {
			return fmt.Errorf("organization not found: %w", err)
		}

		// Hash password
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		// Create admin object
		admin = &public.Admin{
			Name:           req.Name,
			Email:          req.Email,
			Password:       string(hashed),
			OrganizationID: &org.ID,
			Role:           public.OrgAdmin,
		}

		// Save to database
		aq := q.Public.Admin
		if err := aq.WithContext(ctx).Save(admin); err != nil {
			return fmt.Errorf("failed to create admin: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err // Return the error to be handled by the caller
	}
	return admin, nil
}

func (r *adminRepo) GetAdminByEmail(ctx context.Context, queries *db.Queries, email string) (*public.Admin, error) {
	return queries.Public.Admin.WithContext(ctx).Where(queries.Public.Admin.Email.Eq(email)).First()
}

func (r *adminRepo) GetAdminByUUID(ctx context.Context, queries *db.Queries, uuid uuid.UUID) (*public.Admin, error) {
	return queries.Public.Admin.WithContext(ctx).Where(queries.Public.Admin.ID.Eq(uuid)).First()
}

func (r *adminRepo) GetAllAdminsByOrgID(ctx context.Context, queries *db.Queries, orgID uuid.UUID) ([]*public.Admin, error) {
	aq := queries.Public.Admin

	return aq.WithContext(ctx).Where(aq.OrganizationID.Eq(orgID)).Find()
}
