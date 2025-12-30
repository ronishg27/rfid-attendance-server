package dto

import "github.com/google/uuid"

// handlers/dto/member_dto.go
type RegisterMemberDTO struct {
	FullName       string    `json:"name" binding:"required"`
	Email          string    `json:"email" binding:"required,email"`
	RFIDUID        string    `json:"rfid" binding:"required"`
	Role           string    `json:"role"`
	Phone          string    `json:"phone"`
	IsActive       bool      `json:"is_active"`
	Department     string    `json:"department"`
	Status         string    `json:"status"`
	OrganizationId uuid.UUID `json:"org_id" binding:"required"`

	ExpectedCheckIn  string `json:"expected_checkin"`  // "09:00"
	ExpectedCheckOut string `json:"expected_checkout"` // "17:00"

	CreatedById uuid.UUID `json:"created_by_id" binding:"-"`
}

/*
sample data:

{
	"name": "John Doe", //required
	"email": "johndoe@example.com", //required
	"rfid_uid": "1234567890", //required
	"role": "employee",
	"phone": "123-456-7890",
	"is_active": true,
	"department": "Engineering",
	"status": "active",
	"org_id": "{{org_id}}", //required
	"expected_checkin": "09:00",
	"expected_checkout": "17:00"
}
*/
type UpdateMemberDTO struct {
	MemberId       uuid.UUID
	FullName       string
	Email          string
	RFIDUID        string
	Role           string
	Phone          string
	IsActive       bool
	Department     string
	Status         string
	OrganizationId uuid.UUID

	ExpectedCheckIn  string // "09:00"
	ExpectedCheckOut string // "17:00"

	UpdatedById uuid.UUID
}
