package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/internal/services"
	"github.com/ronishg27/rfid_attendance/repo"
	"github.com/ronishg27/rfid_attendance/utils"
	"golang.org/x/crypto/bcrypt"
)

type OrgAdminReq struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// post api/organization/:org-id/admin; sysadmin handler
func RegisterAdminHandler(queries *db.Queries, adminRepo repo.AdminRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Handle HTTP input
		var req OrgAdminReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		orgUUID := utils.GetOrgParam(c)

		// 2. Convert HTTP request to Repo request and call the repo
		repoRequest := repo.OrgAdminCreateRequest{
			Name:     req.Name,
			Email:    req.Email,
			Password: req.Password,
		}

		admin, err := adminRepo.CreateOrgAdmin(c.Request.Context(), queries, orgUUID, repoRequest)
		// 3. Handle the result and send HTTP response
		if err != nil {
			// You can check error types here to return more specific HTTP status codes
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to create admin"})
			return
		}

		// AdminResponse is a safe struct for HTTP responses
		type AdminResponse struct {
			ID    uuid.UUID         `json:"id"`
			Name  string            `json:"name"`
			Email string            `json:"email"`
			Role  public.AdminLevel `json:"role"`
			// OrganizationID is omitted or included based on need
		}

		// In the handler, before returning:
		safeAdmin := AdminResponse{
			ID:    admin.ID,
			Name:  admin.Name,
			Email: admin.Email,
			Role:  admin.Role,
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Org admin created successfully",
			"admin":   safeAdmin,
		})

	}
}

// post api/auth/login
func AdminLoginHandler(queries *db.Queries, authService services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid request payload", "status": false})
			return
		}

		aq := queries.Public.Admin
		admin, err := aq.WithContext(c).
			Where(aq.Email.Eq(req.Email)).First()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Invalid Credentials", "status": false})
			return
		}

		// password check
		if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid Credentials", "status": false})
			return
		}

		token, _ := utils.GenerateJWT(admin.ID, admin.Role)
		c.SetCookie(
			"auth_token", // cookie name
			token,        // your JWT token
			3600,         // max age in seconds (e.g., 1 hour)
			"/",          // path
			"",           // domain (empty means current domain)
			false,        // secure (HTTPS only)
			true,         // HttpOnly (no JavaScript access)
		)

		// return if the admin is System Admin
		if admin.Role == public.SysAdmin {
			c.JSON(http.StatusOK, gin.H{"message": "login successful", "admin": admin, "status": true})
			return
		}

		orgId := admin.OrganizationID
		// find organization schema
		oq := queries.Public.Organization
		org, err := oq.WithContext(c).
			Where(oq.ID.Eq(orgId)).First()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "status": false})
			return
		}

		// setting schema to header
		orgSchema := org.Schema
		if orgSchema == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Organization schema not found", "status": false})
			return
		}
		c.Header("X-tenant-ID", orgSchema)

		c.JSON(http.StatusOK, gin.H{"message": "login successful", "admin": admin, "status": true})
	}
}

// post api/auth/logout
func LogoutHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.SetCookie("auth_token", "", -1, "/", "", false, true)
		c.JSON(http.StatusOK, gin.H{"message": "logout successful",
			"user_id": c.GetString("user_id"),
			"status":  true,
		})
	}
}

func MeHandler(queries *db.Queries) gin.HandlerFunc {

	return func(c *gin.Context) {
		userId := utils.GetUserUuid(c)
		aq := queries.Public.Admin

		admin, err := aq.WithContext(c.Request.Context()).Where(aq.ID.Eq(userId)).First()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "message": "Failed to fetch admin details", "status": false})
			return
		}
		c.JSON(http.StatusOK, gin.H{"admin": admin, "status": true})
	}
}
