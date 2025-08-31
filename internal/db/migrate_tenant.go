package db

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"gorm.io/gorm"
)

func ProvisionTenant(queries *Queries, org *public.Organization, ctx *gin.Context) error {
	// begin transaction

	err := queries.DB.Transaction(func(tx *gorm.DB) error {
		txQueries := queries.WithTx(tx)
		oq := txQueries.Public.Organization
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
