package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"gorm.io/gorm"
)

type AttendanceService interface {
	ProcessScan(
		ctx context.Context,
		tq *my_queries.Query,
		memberID uuid.UUID,
		scanTime time.Time,
		loc *time.Location,
	) (*tenant.AttendanceRecord, ScanResult, error)
}

type attendanceService struct {
	// Add necessary dependencies here
	queries *db.Queries
}

func NewAttendanceService(tq *db.Queries) AttendanceService {
	return &attendanceService{
		// Initialize dependencies here
		queries: tq,
	}
}

func (s *attendanceService) ProcessScan(
	ctx context.Context,
	tq *my_queries.Query,
	memberID uuid.UUID,
	scanTime time.Time,
	loc *time.Location,
) (
	*tenant.AttendanceRecord,
	ScanResult,
	error,
) {

	// TODO: consider all the edge cases like late check-in, early check-out, multiple scans etc.
	// today := scanTime.Truncate(24 * time.Hour)

	today := startOfDay(scanTime, loc)
	tA := tq.AttendanceRecord

	// check of attendance record exists for today
	attendance, err := tA.WithContext(ctx).Where(
		tA.MemberID.Eq(memberID),
		tA.Day.Eq(today),
	).First()

	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, "", err
	}

	// First scan -> Check-in
	if attendance == nil {
		rec := &tenant.AttendanceRecord{
			ID:       uuid.New(),
			MemberID: memberID,
			Day:      today,
			CheckIn:  &scanTime,
			Status:   "present",
		}
		return rec, ScanCheckIn, tA.WithContext(ctx).Create(attendance)
	}
	// if check-in exists but no check-out, set check-out

	if attendance.CheckIn != nil && attendance.CheckOut == nil {
		attendance.CheckOut = &scanTime
		return attendance, ScanCheckOut, tA.WithContext(ctx).Save(attendance)
	}

	return attendance, ScanIgnored, nil // prevent multiple check-ins/outs
}

// helper function to get start of day in given location
func startOfDay(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

type ScanResult string

const (
	ScanCheckIn  ScanResult = "check_in"
	ScanCheckOut ScanResult = "check_out"
	ScanIgnored  ScanResult = "ignored"
)
