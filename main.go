package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/routes"
)

func main() {

	config.InitDB()

	r := gin.Default()
	queries := db.NewQueries(config.DB)

	// seed initial data
	config.SeedSuperAdmin(queries.Public)

	r.Use(func(c *gin.Context) {
		c.Set("db", queries)
		c.Next()
	})

	routes.SetupRoutes(r, queries)

	err := r.Run(":3000")
	if err != nil {
		panic(err)
	}

}
