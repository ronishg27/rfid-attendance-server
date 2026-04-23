package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
)

type AttendanceRepository interface {
	GetAttendanceByDateRange(ctx context.Context, q *my_queries.Query, startDate, endDate time.Time) ([]*tenant.AttendanceRecord, error)
	GetAttendanceByMemberAndDateRange(ctx context.Context, q *my_queries.Query, memberID uuid.UUID, startDate, endDate time.Time) ([]*tenant.AttendanceRecord, error)
	GetAttendanceByMember(ctx context.Context, q *my_queries.Query, memberID uuid.UUID) ([]*tenant.AttendanceRecord, error)
	GetAttendanceByDate(ctx context.Context, q *my_queries.Query, date time.Time) ([]*tenant.AttendanceRecord, error)
	GetAttendanceRecordByID(ctx context.Context, q *my_queries.Query, recordID uuid.UUID) (*tenant.AttendanceRecord, error)
}

type attendanceRepo struct{}

func NewAttendanceRepository() AttendanceRepository {
	return &attendanceRepo{}
}

func (r *attendanceRepo) GetAttendanceByDateRange(ctx context.Context, q *my_queries.Query, startDate, endDate time.Time) ([]*tenant.AttendanceRecord, error) {
	tA := q.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(
		tA.Day.Gte(startDate),
		tA.Day.Lte(endDate),
	).Find()
	return records, err
}

func (r *attendanceRepo) GetAttendanceByMemberAndDateRange(ctx context.Context, q *my_queries.Query, memberID uuid.UUID, startDate, endDate time.Time) ([]*tenant.AttendanceRecord, error) {
	tA := q.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(
		tA.MemberID.Eq(memberID),
		tA.Day.Gte(startDate),
		tA.Day.Lte(endDate),
	).Order(tA.Day).Find()
	return records, err
}

func (r *attendanceRepo) GetAttendanceByMember(ctx context.Context, q *my_queries.Query, memberID uuid.UUID) ([]*tenant.AttendanceRecord, error) {
	tA := q.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(tA.MemberID.Eq(memberID)).Order(tA.Day.Desc()).Find()
	return records, err
}

func (r *attendanceRepo) GetAttendanceByDate(ctx context.Context, q *my_queries.Query, date time.Time) ([]*tenant.AttendanceRecord, error) {
	tA := q.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(tA.Day.Eq(date)).Find()
	return records, err
}

func (r *attendanceRepo) GetAttendanceRecordByID(ctx context.Context, q *my_queries.Query, recordID uuid.UUID) (*tenant.AttendanceRecord, error) {
	tA := q.AttendanceRecord
	record, err := tA.WithContext(ctx).Where(tA.ID.Eq(recordID)).First()
	return record, err
}
