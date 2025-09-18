package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

type OrganizationRepository interface {
}

type organizationRepo struct{}

func NewOrganizationRepository() OrganizationRepository {
	return &organizationRepo{}
}

type OrganizationCreateRequest struct {
	Name       string
	Email      string
	SchemaName string
	Phone      string
	Address    string
}

func (r *organizationRepo) RegisterOrganization(ctx context.Context, queries *db.Queries, orgUUID uuid.UUID, req OrganizationCreateRequest) (*public.Organization, error) {

	return nil, nil
}
