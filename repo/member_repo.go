package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
)

type MemberRepository interface {
	CreateMember(ctx context.Context, tq *my_queries.Query, member *MemberHandler) (*tenant.Member, error)
	GetMemberByRFID(ctx context.Context, tq *my_queries.Query, rfid string) (*tenant.Member, error)
	GetAllOrgMembers(ctx context.Context, tq *my_queries.Query) ([]*tenant.Member, error)
	GetMemberByID(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID) (*tenant.Member, error)
	UpdateMember(ctx context.Context, tq *my_queries.Query, member *tenant.Member) error
	DeleteMember(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID) error
}

type memberRepository struct{}

func NewMemberRepository() MemberRepository {
	return &memberRepository{}
}

type MemberHandler struct {
	RFID             string     `json:"rfid_uid" binding:"required"`
	Name             string     `json:"name" binding:"required"`
	Email            string     `json:"email" binding:"required,email"`
	Phone            string     `json:"phone"`
	Role             string     `json:"role"`
	Department       string     `json:"department"`
	ExpectedCheckIn  string     `json:"expected_checkin"`
	ExpectedCheckOut string     `json:"expected_checkout"`
	CreatedByID      *uuid.UUID `json:"-"`
}

func (r *memberRepository) CreateMember(ctx context.Context, tq *my_queries.Query, member *MemberHandler) (*tenant.Member, error) {

	newMember := &tenant.Member{
		RFIDUID:          member.RFID,
		Name:             member.Name,
		Email:            member.Email,
		Phone:            member.Phone,
		Role:             member.Role,
		Department:       member.Department,
		ExpectedCheckIn:  member.ExpectedCheckIn,
		ExpectedCheckOut: member.ExpectedCheckOut,
		CreatedById:      (member.CreatedByID),
	}

	err := tq.Member.WithContext(ctx).Create(newMember)

	return newMember, err
}

func (r *memberRepository) GetMemberByRFID(ctx context.Context, tq *my_queries.Query, rfid string) (*tenant.Member, error) {
	member, err := tq.Member.WithContext(ctx).Where(tq.Member.RFIDUID.Eq(rfid)).First()
	return member, err
}

func (r *memberRepository) GetAllOrgMembers(ctx context.Context, tq *my_queries.Query) ([]*tenant.Member, error) {

	return tq.Member.WithContext(ctx).Find()
}

func (r *memberRepository) GetMemberByID(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID) (*tenant.Member, error) {
	return tq.Member.WithContext(ctx).Where(tq.Member.ID.Eq(memberID)).First()
}

func (r *memberRepository) UpdateMember(ctx context.Context, tq *my_queries.Query, member *tenant.Member) error {
	return tq.Member.WithContext(ctx).Save(member)
}

func (r *memberRepository) DeleteMember(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID) error {
	_, err := tq.Member.WithContext(ctx).Where(tq.Member.ID.Eq(memberID)).Delete()
	return err
}
