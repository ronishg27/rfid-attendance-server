package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/ronishg27/rfid_attendance/internal/models/public"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/utils"
	"golang.org/x/crypto/bcrypt"
)

func SeedSuperAdmin(query *my_queries.Query) {

	aq := query.Admin

	count, err := aq.Where(aq.Role.Eq(string(public.SysAdmin))).Count()
	if err != nil {
		log.Println("Error checking for existing super admin:", err)
		return
	}
	if count > 0 {
		log.Println("Super admin already exists, skipping seed.")
		return
	}

	err = godotenv.Load()
	utils.HandleError(err, true)

	password := os.Getenv("SUPER_ADMIN_PASSWORD")
	email := os.Getenv("SUPER_ADMIN_EMAIL")

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		panic(err.Error())
	}

	admin := public.Admin{
		Name:     "Super Admin",
		Email:    email,
		Password: string(passwordHash),
		Role:     public.SysAdmin,
	}

	log.Println("Seeding super admin...")
	err = aq.Create(&admin)
	if err != nil {
		panic(err.Error())
	}
	log.Println("Super admin seeded successfully.")

}
