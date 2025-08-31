package db

import (
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"gorm.io/gorm"
)

type Queries struct {
	DB     *gorm.DB
	Public *my_queries.Query
}

// tenant query factory
func (q *Queries) Tenant(db *gorm.DB, schema string) (*my_queries.Query, error) {
	tenantDB := db.Session(&gorm.Session{NewDB: true})
	if err := tenantDB.Exec("SET search_path TO ?", schema).Error; err != nil {
		return nil, err
	}
	return my_queries.Use(tenantDB), nil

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
