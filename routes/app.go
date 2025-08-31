// You can put this in a new file, e.g., `app.go`
package routes

import (
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/repo"
)

// App holds all the dependencies for our application.
// This makes it easy to pass them around and manage their lifetime.
type App struct {
	Queries   *db.Queries
	AdminRepo repo.AdminRepository
	// Add other repositories here in the future:
	// UserRepo    repo.UserRepository
	// DeviceRepo  repo.DeviceRepository
}

// NewApp is a factory function to create a new App instance.
func NewApp(queries *db.Queries) *App {
	return &App{
		Queries:   queries,
		AdminRepo: repo.NewAdminRepository(), // Initialize all your repos here
	}
}
