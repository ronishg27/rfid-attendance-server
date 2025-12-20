package db

import (
	"context"
	"fmt"
	"log"

	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/utils"
	"gorm.io/gorm"
)

func ProvisionTenant(queries *Queries, org *public.Organization, ctx context.Context) error {
	// begin transaction

	err := queries.DB.Transaction(func(tx *gorm.DB) error {
		txQueries := queries.WithTx(tx)
		oq := txQueries.Public.Organization

		// 0. check for email or schema existence
		exists, err := oq.WithContext(ctx).Where(oq.Email.Eq(org.Email)).Or(oq.Schema.Eq(org.Schema)).First()
		if err == nil && exists != nil {
			if exists.Email == org.Email {
				log.Printf("[ProvisionTenant] Organization with given email already exists")
				return utils.ErrOrgEmailExists

			} else {
				log.Printf("[ProvisionTenant] Organization with given schema already exists")
				return utils.ErrOrgSchemaExists
			}

		}
		// 1. Insert org into public.organizations
		if err := oq.WithContext(ctx).Create(org); err != nil {
			log.Printf("[ProvisionTenant] Failed to create organization: %v", err)
			return fmt.Errorf("failed to create organization: %w", err) // rollback
		}
		return nil //commit
	})

	if err != nil {
		return err
	}
	// creating new session
	tenantDB := queries.DB.Session(&gorm.Session{NewDB: true})

	// 2. Create schema
	schemaName := org.Schema
	createSchemaSQL := fmt.Sprintf(`CREATE SCHEMA IF NOT EXISTS %s`, schemaName)
	if err := tenantDB.Exec(createSchemaSQL).Error; err != nil {
		log.Printf("[ProvisionTenant] Failed to create schema %s: %v", schemaName, err)
		return fmt.Errorf("failed to create schema: %w", err)
	}

	if err := tenantDB.Exec(fmt.Sprintf("SET search_path TO %s", schemaName)).Error; err != nil {
		log.Printf("[ProvisionTenant] Failed to set search_path to %s: %v", schemaName, err)
		return fmt.Errorf("failed to set search_path: %w", err)
	}

	if err := tenantDB.AutoMigrate(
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
	queries.DB.Exec("SET search_path TO public")
	return nil

}
