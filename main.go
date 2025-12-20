package main

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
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

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
		},
		// list of allowed origins
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},                // allowed HTTP methods
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Tenant-ID"}, // allowed headers
		ExposeHeaders:    []string{"Content-Length", "Authorization"},                        // expose headers
		AllowCredentials: true,                                                               // whether to allow credentials (cookies, authorization headers, etc.)
		MaxAge:           12 * time.Hour,
	}))

	// r.Use(cors.Default())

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
