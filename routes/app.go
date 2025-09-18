// You can put this in a new file, e.g., `app.go`
package routes

import (
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/services"
	"github.com/ronishg27/rfid_attendance/repo"
)

// App holds all the dependencies for our application.
// This makes it easy to pass them around and manage their lifetime.
type App struct {
	Queries     *db.Queries
	AdminRepo   repo.AdminRepository
	AuthService services.AuthService

	// Add other repositories here in the future:
	// UserRepo    repo.UserRepository
	// DeviceRepo  repo.DeviceRepository
}

// NewApp is a factory function to create a new App instance.
func NewApp(queries *db.Queries) *App {
	// First, create the repositories
	adminRepo := repo.NewAdminRepository()

	// Then, create services that depend on those repositories
	authService := services.NewAuthService(adminRepo) // Inject the repo here
	return &App{
		Queries:     queries,
		AdminRepo:   adminRepo, // Initialize all your repos here
		AuthService: authService,
	}
}
