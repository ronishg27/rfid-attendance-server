package db

import (
	"errors"
	"log"
	"regexp"

	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"gorm.io/gorm"
)

type Queries struct {
	DB     *gorm.DB
	Public *my_queries.Query
}

// tenant query factory
func (q *Queries) Tenant(schema string) (*my_queries.Query, *gorm.DB, error) {
	// Check if the schema is valid before executing the query
	if schema == "" {
		log.Println("Schema name cannot be empty")
		return nil, nil, errors.New("schema name cannot be empty")
	}

	var validSchema = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

	if !validSchema.MatchString(schema) {
		return nil, nil, errors.New("invalid schema name")
	}

	log.Println("Switching to tenant schema:", schema)

	tx := q.DB.Begin()
	if tx.Error != nil {
		return nil, nil, tx.Error
	}

	// tenantDB := q.DB.Session(&gorm.Session{NewDB: true})

	if err := tx.Exec(`SET search_path TO "` + schema + `", public`).Error; err != nil {
		tx.Rollback()
		return nil, nil, err
	}

	// Return the query object for the tenant database
	return my_queries.Use(tx), tx, nil

}

func NewQueries(db *gorm.DB) *Queries {
	return &Queries{
		DB:     db,
		Public: my_queries.Use(db),
	}
}

func (q *Queries) WithTx(tx *gorm.DB) *Queries {
	return &Queries{
		DB:     tx,
		Public: my_queries.Use(tx),
	}
}
