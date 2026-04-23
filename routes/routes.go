package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/ronishg27/rfid_attendance/handlers"
	"github.com/ronishg27/rfid_attendance/internal/middleware"
)

func SetupRoutes(r *gin.Engine, app *App) {
	api := r.Group("/api")
	// 🟢 Health
	api.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// rfid scan

	api.POST("/scan", handlers.HandleRFIDScan(app.Queries, app.AttendanceService, app.ScanLogService))
	api.GET("/scan/logs",
		middleware.JWTAuthMiddleware(),
		middleware.TenantMiddleware(app.Queries),
		handlers.GetAllScanLogs(app.Queries, app.ScanLogService),
	)

	// 🟢 Auth
	auth := api.Group("/auth")
	{
		auth.POST("/login", handlers.AdminLoginHandler(app.Queries, app.AuthService))
		auth.POST("/logout", middleware.JWTAuthMiddleware(), handlers.LogoutHandler())
		auth.GET("/me", middleware.JWTAuthMiddleware(), handlers.MeHandler(app.Queries))
	}

	api.POST("/organizations", middleware.JWTAuthMiddleware(), handlers.RegisterOrganizationHandler(app.Queries))

	// 🟢 Organizations (super_admin only)
	orgs := api.Group("/organizations", middleware.JWTAuthMiddleware(), middleware.SuperAdminMiddleware())
	{
		// orgs.POST("/", handlers.RegisterOrganizationHandler)      // create org
		orgs.POST("/:org_id/admins", handlers.RegisterAdminHandler(app.Queries, app.AdminRepo)) // add admin
		orgs.GET("/", handlers.GetAllOrganizations(app.Queries, app.OrgRepo))
		orgs.GET("/:org_id", handlers.GetOrganizationByID(app.Queries, app.OrgRepo))
		orgs.DELETE("/:org_id", handlers.DeleteOrganization(app.Queries, app.OrgRepo))
	}

	tenantRoutes := api.Group("/organization", middleware.JWTAuthMiddleware(), middleware.TenantMiddleware(app.Queries))
	{
		tenantRoutes.GET("/", handlers.GetRespectiveOrganization(app.Queries, app.OrgRepo))
		tenantRoutes.PUT("/", handlers.UpdateOrganizationHandler(app.Queries, app.OrgRepo))
		tenantRoutes.GET("/admins", handlers.GetAllOrgAdmins(app.Queries, app.AdminRepo))
	}

	api.DELETE("/db/reset", handlers.ResetDBHandler(app.Queries))

	// 🟢 Tenant routes (org-admin)
	tenant := api.Group("/tenant",
		middleware.JWTAuthMiddleware(),
		middleware.TenantMiddleware(app.Queries),
	)
	{
		// Members
		tenant.GET("/members", handlers.GetAllMembers(app.MemberRepo))
		tenant.POST("/members", handlers.RegisterNewMemberHandler(app.MemberService))
		tenant.GET("/members/:id", handlers.GetMemberByID(app.MemberRepo))
		tenant.PUT("/members/:id", handlers.UpdateMember(app.MemberRepo))
		tenant.DELETE("/members/:id", handlers.DeleteMember(app.MemberRepo))

		// Attendance Records
		tenant.GET("/attendance/date-range", handlers.GetAttendanceByDateRange(app.AttendanceRepo))
		tenant.GET("/attendance/member/:member_id", handlers.GetAttendanceByMember(app.AttendanceRepo))
		tenant.GET("/attendance/date", handlers.GetAttendanceByDate(app.AttendanceRepo))

		// Attendance Reports & Summaries
		tenant.GET("/reports/member-summary/:member_id", handlers.GetMemberAttendanceSummary(app.AttendanceReportService))
		tenant.GET("/reports/daily-summary", handlers.GetDailySummary(app.AttendanceReportService))
		tenant.GET("/reports/attendance-trend", handlers.GetAttendanceTrend(app.AttendanceReportService))
		tenant.GET("/reports/member-detailed/:member_id", handlers.GetMemberDetailedReport(app.AttendanceReportService))
	}

}
