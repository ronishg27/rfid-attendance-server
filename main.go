package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/routes"
	"github.com/ronishg27/rfid_attendance/utils"
)

func main() {
	queries := config.LoadDatabase()

	// seed initial data
	config.SeedSuperAdmin(queries)

	// setup organization name validation
	if err := utils.RegisterValidators(); err != nil {
		log.Fatalf("Validator setup error: %v", err)
	}

	app := routes.NewApp(queries)
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Set("db", queries)
		c.Next()
	})

	routes.SetupRoutes(r, app)

	err := r.Run(":3000")
	if err != nil {
		panic(err)
	}

}
