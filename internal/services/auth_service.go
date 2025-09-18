package services

import (
	"context"
	"errors"

	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/repo"
	"github.com/ronishg27/rfid_attendance/utils"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	LoginAdmin(ctx context.Context, queries *db.Queries, email, password string) (string, *public.Admin, error) // Returns JWT token and admin info
	// LogoutAdmin(ctx context.Context, tokenString string) error
	// ValidateToken(ctx context.Context, tokenString string) (*utils.Claims, error)
}

type authService struct {
	adminRepo repo.AdminRepository
}

// LogoutAdmin implements AuthService.

func NewAuthService(adminRepo repo.AdminRepository) AuthService {
	return &authService{
		adminRepo: adminRepo,
	}
}

func (s *authService) LoginAdmin(ctx context.Context, queries *db.Queries, email, password string) (string, *public.Admin, error) {
	// 1. Find admin by email using repo
	admin, err := s.adminRepo.GetAdminByEmail(ctx, queries, email)
	if err != nil {
		// Use a generic error message for security (don't reveal if email exists)
		return "", nil, errors.New("Invalid credentials")
	}

	// 2. Compare password using bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password))
	if err != nil {
		return "", nil, errors.New("Invalid credentials")
	}

	// 3. Generate JWT token
	tokenString, err := utils.GenerateJWT(admin.ID, admin.Role)
	if err != nil {
		return "", nil, errors.New("could not generate token")
	}

	// 4. Return the token and the admin info (without password)
	admin.Password = "" // Sanitize the object before returning
	return tokenString, admin, nil

}
