package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
)

func GenerateJWT(userID uuid.UUID, role public.AdminLevel) string {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,

		"exp": time.Now().Add(1 * time.Hour).Unix(),
	})

	signedToken, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	return signedToken
}
