package repo

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"gorm.io/gen"
	"gorm.io/gorm"
)

type OrganizationRepository interface {
	RegisterOrganization(ctx context.Context, queries *db.Queries, orgUUID uuid.UUID, req OrganizationCreateRequest) (*public.Organization, error)
	GetOrganizationByID(ctx context.Context, queries *db.Queries, orgID uuid.UUID) (*public.Organization, error)
	GetAllOrganizations(ctx context.Context, queries *db.Queries) ([]*public.Organization, error)
	GetOrganizationBySchema(ctx context.Context, queries *db.Queries, schemaName string) (*public.Organization, error)
	DeleteOrganization(ctx context.Context, queries *db.Queries, org *public.Organization) error
	UpdateOrganization(ctx context.Context, queries *db.Queries, orgID uuid.UUID, updateData map[string]interface{}) (gen.ResultInfo, error)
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

func (r *organizationRepo) RegisterOrganization(
	ctx context.Context,
	queries *db.Queries,
	orgUUID uuid.UUID,
	req OrganizationCreateRequest,
) (*public.Organization, error) {
	org := &public.Organization{
		Name:    req.Name,
		Email:   req.Email,
		Schema:  req.SchemaName,
		Phone:   req.Phone,
		Address: req.Address,
	}
	if orgUUID != uuid.Nil {
		org.ID = orgUUID
	}

	if err := db.ProvisionTenant(queries, org, ctx); err != nil {
		return nil, err
	}

	return org, nil
}

func (r *organizationRepo) GetOrganizationByID(ctx context.Context, queries *db.Queries, orgID uuid.UUID) (*public.Organization, error) {
	oq := queries.Public.Organization
	org, err := oq.WithContext(ctx).Where(oq.ID.Eq(orgID)).First()

	return org, err
}

func (r *organizationRepo) GetAllOrganizations(ctx context.Context, queries *db.Queries) ([]*public.Organization, error) {
	var sp string
	queries.DB.Raw("SHOW search_path").Scan(&sp)
	log.Println("Current search_path:", sp)

	oq := queries.Public.Organization
	orgs, err := oq.WithContext(ctx).Find()
	return orgs, err
}

func (r *organizationRepo) GetOrganizationBySchema(ctx context.Context, queries *db.Queries, schemaName string) (*public.Organization, error) {
	oq := queries.Public.Organization

	org, err := oq.WithContext(ctx).Where(oq.Schema.Eq(schemaName)).First()
	return org, err
}

func (r *organizationRepo) DeleteOrganization(ctx context.Context, queries *db.Queries, org *public.Organization) error {

	err := queries.DB.Transaction(func(tx *gorm.DB) error {
		queriesTx := db.NewQueries(tx)
		oqTx := queriesTx.Public.Organization

		// 2. Drop tenant schema
		dropSQL := fmt.Sprintf("DROP SCHEMA IF EXISTS %q CASCADE", org.Schema)
		if err := tx.Exec(dropSQL).Error; err != nil {
			return err
		}

		// 3. delete org entry
		_, err := oqTx.WithContext(ctx).Where(oqTx.ID.Eq(org.ID)).Delete()
		if err != nil {
			return err
		}

		return nil
	})

	return err
}

func (r *organizationRepo) UpdateOrganization(ctx context.Context, queries *db.Queries, orgID uuid.UUID, updateData map[string]interface{}) (gen.ResultInfo, error) {

	oq := queries.Public.Organization

	res, err := oq.WithContext(ctx).Where(oq.ID.Eq(orgID)).Updates(updateData)

	return res, err
}
