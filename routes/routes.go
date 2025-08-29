package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ronishg27/rfid_attendance/handlers"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/middleware"
)

// func SetupRoutes2(r *gin.Engine) {
// apiRoutes := r.Group("/api")
// adminRoutes := r.Group("/api/admin")
// adminOrgRoutes := adminRoutes.Group("/org")

// apiRoutes.POST("/scan", controllers.HandleRFIDScan)
// apiRoutes.POST("/register", middleware.JWTAuthMiddleware(), controllers.RegisterUser)

// adminRoutes.POST("/login", controllers.AdminSignIn)
// adminRoutes.POST("/logout", middleware.JWTAuthMiddleware(), controllers.AdminLogout)

// adminOrgRoutes.POST("/", middleware.JWTAuthMiddleware(), controllers.CreateOrganization)
// adminOrgRoutes.GET("/", middleware.JWTAuthMiddleware(), controllers.GetAllOrganizations)
// adminOrgRoutes.GET("/:orgID", middleware.JWTAuthMiddleware(), controllers.GetOrganization)
// adminOrgRoutes.PUT("/:orgID", middleware.JWTAuthMiddleware(), controllers.UpdateOrganization)
// adminOrgRoutes.DELETE("/:orgID", middleware.JWTAuthMiddleware(), controllers.DeleteOrganization)
// }

func SetupRoutes(r *gin.Engine, queries *db.Queries) {
	api := r.Group("/api")

	// 🟢 Health
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// rfid scan
	api.POST("/scan", handlers.HandleRFIDScan)

	// 🟢 Auth
	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.AdminLoginHandler)
		auth.POST("/logout", handlers.LogoutHandler)
	}

	// 🟢 Organizations (super_admin only)
	orgs := api.Group("/organizations", middleware.JWTAuthMiddleware(), middleware.SuperAdminMiddleware())
	{
		orgs.POST("/", handlers.SRegisterOrganizationHandler)        // create org
		orgs.POST("/:org_id/admins", handlers.SRegisterAdminHandler) // add admin
		orgs.GET("", handlers.SGetAllOrganizations)
		orgs.GET("/:id", handlers.SGetOrganizationByID)
		orgs.DELETE("/:id", handlers.SDeleteOrganization)
	}

	api.DELETE("/db/reset", handlers.ResetDBHandler)

	// 🟢 Tenant routes (org-admin)
	// tenant := api.Group("",
	// 	middleware.JWTAuthMiddleware(),
	// 	middleware.TenantMiddleware(queries),
	// )
	// {
	// tenant.GET("/members", handlers.ListMembersHandler)
	// tenant.POST("/members", handlers.CreateMemberHandler)
	// }
}
