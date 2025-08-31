package handlers

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

func ResetDBHandler(queries *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		dbInstance := queries.DB

		// Step 1: Drop all non-system schemas
		var schemas []string
		if err := dbInstance.
			Model(&public.Organization{}).
			Pluck("schema", &schemas).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   "failed to list org schemas",
				"details": err.Error(),
			})
			return
		}

		for _, schema := range schemas {
			drop := `DROP SCHEMA IF EXISTS "` + schema + `" CASCADE;`
			if err := dbInstance.Exec(drop).Error; err != nil {
				log.Printf("[ResetDB] Failed to drop schema %s: %v", schema, err)
			}
		}

		// Step 2: Drop all tables in public
		var tables []string
		if err := dbInstance.Raw(`
		SELECT tablename
		FROM pg_tables
		WHERE schemaname = 'public'
	`).Scan(&tables).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list tables in public", "details": err.Error()})
			return
		}

		if len(tables) > 0 {
			drop := "DROP TABLE IF EXISTS " + strings.Join(quoteTables(tables), ", ") + " CASCADE;"
			if err := dbInstance.Exec(drop).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to drop public tables", "details": err.Error()})
				return
			}
		}

		// re-initialize the database and seed initial data
		queries := config.LoadDatabase()
		// seed initial data

		config.SeedSuperAdmin(queries)

		c.JSON(http.StatusOK, gin.H{"message": "Database reset successfully (all schemas & tables dropped)"})
	}
}

// helper: wrap table names in quotes
func quoteTables(tables []string) []string {
	quoted := make([]string, len(tables))
	for i, t := range tables {
		quoted[i] = `"` + t + `"`
	}
	return quoted
}
