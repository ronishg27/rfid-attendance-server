package db

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"gorm.io/gorm"
)

func ProvisionTenant(db *gorm.DB, org *public.Organization, ctx *gin.Context) error {
	// begin transaction
	err := db.Transaction(func(tx *gorm.DB) error {
		q := NewQueries(tx)
		oq := q.Public.Organization

		// 0. check if org exists with same email or schema name
		existingOrg, err := oq.WithContext(ctx).Where(
			oq.Email.Eq(org.Email),
		).Or(
			oq.Schema.Eq(org.Schema),
		).First()

		if err != nil {
			log.Printf("[ProvisionTenant] Failed to check if organization exists: %v", err)
			return fmt.Errorf("failed to check if organization exists: %w", err)
		}

		if existingOrg != nil {
			log.Printf("[ProvisionTenant] Organization already exists: %v", existingOrg)
			return fmt.Errorf("organization already exists: %w", err)
		}

		// 1. Insert org into public.organizations
		if err := oq.WithContext(ctx).Create(org); err != nil {
			log.Printf("[ProvisionTenant] Failed to create organization: %v", err)
			return fmt.Errorf("failed to create organization: %w", err) // rollback
		}

		// 2. Create schema
		schemaName := org.Schema
		createSchemaSQL := fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS %s`, schemaName)
		if err := tx.Exec(createSchemaSQL).Error; err != nil {
			log.Printf("[ProvisionTenant] Failed to create schema %s: %v", schemaName, err)
			return fmt.Errorf("failed to create schema: %w", err)
		}

		// 3. Set search_path and migrate tenant models
		tenantTx := tx.Session(&gorm.Session{NewDB: true})
		if err := tenantTx.Exec(fmt.Sprintf("SET search_path TO %s", schemaName)).Error; err != nil {
			log.Printf("[ProvisionTenant] Failed to set search_path to %s: %v", schemaName, err)
			return fmt.Errorf("failed to set search_path: %w", err)
		}
		if err := tenantTx.AutoMigrate(
			&tenant.Member{},
			&tenant.AttendanceRecord{},
			&tenant.ScanLog{},
			&tenant.Device{},
			&tenant.Role{},
			&tenant.Shift{},
		); err != nil {
			log.Printf("[ProvisionTenant] Failed to migrate tenant schema %s: %v", schemaName, err)
			return fmt.Errorf("failed to migrate tenant schema: %w", err)

		}
		log.Printf("[ProvisionTenant] Tenant provisioned successfully: org_id=%s schema=%s", org.ID, schemaName)
		return nil //commit
	})

	if err != nil {
		log.Printf("[ProvisionTenant] Transaction rolled back: %v", err)
	}

	return err
}
