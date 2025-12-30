package services

import (
	"context"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/handlers/dto"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/repo"
)

type MemberService interface {
	// Define methods related to member management here
	RegisterMember(ctx context.Context, q *my_queries.Query, memberData dto.RegisterMemberDTO, orgId uuid.UUID) (*tenant.Member, error)
	GetMemberByRFID(ctx context.Context, q *my_queries.Query, rfid string) (*tenant.Member, error)
	GetAllOrgMembers(ctx context.Context, q *my_queries.Query) ([]*tenant.Member, error)
	GetMemberByID(ctx context.Context, q *my_queries.Query, memberID uuid.UUID) (*tenant.Member, error)
	UpdateMember(ctx context.Context, q *my_queries.Query, member *tenant.Member) error
}

type memberService struct {
	// Add dependencies like repositories if needed
	memberRepo repo.MemberRepository
	adminRepo  repo.AdminRepository
}

func NewMemberService(memberRepo repo.MemberRepository) MemberService {
	adminRepo := repo.NewAdminRepository()
	return &memberService{
		memberRepo: memberRepo,
		adminRepo:  adminRepo,
	}
}

func (s *memberService) RegisterMember(ctx context.Context, tq *my_queries.Query, memberData dto.RegisterMemberDTO, orgId uuid.UUID) (*tenant.Member, error) {
	// Implement the logic to register a new member

	// fetch data from dto and create tenant.Member
	member := &tenant.Member{
		Name:             memberData.FullName,
		Email:            memberData.Email,
		RFIDUID:          memberData.RFIDUID,
		Role:             memberData.Role,
		Phone:            memberData.Phone,
		IsActive:         memberData.IsActive,
		Department:       memberData.Department,
		Status:           memberData.Status,
		ExpectedCheckIn:  memberData.ExpectedCheckIn,
		ExpectedCheckOut: memberData.ExpectedCheckOut,

		OrganizationId: orgId,

		CreatedById: &memberData.CreatedById,
	}

	// fetch admin user from db and set it to CreatedBy
	// s.adminRepo.GetAdminByUUID(ctx, , *member.CreatedById)

	return s.memberRepo.CreateMember(ctx, tq, member)
}

func (s *memberService) GetMemberByRFID(ctx context.Context, q *my_queries.Query, rfid string) (*tenant.Member, error) {
	return s.memberRepo.GetMemberByRFID(ctx, q, rfid)
}

func (s *memberService) GetAllOrgMembers(ctx context.Context, q *my_queries.Query) ([]*tenant.Member, error) {
	return s.memberRepo.GetAllOrgMembers(ctx, q)
}

func (s *memberService) GetMemberByID(ctx context.Context, q *my_queries.Query, memberID uuid.UUID) (*tenant.Member, error) {
	return s.memberRepo.GetMemberByID(ctx, q, memberID)
}

func (s *memberService) UpdateMember(ctx context.Context, q *my_queries.Query, member *tenant.Member) error {
	return s.memberRepo.UpdateMember(ctx, q, member)
}
