package services

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/handlers/dto"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
)

type AttendanceReportService interface {
	GetMemberAttendanceSummary(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID, startDate, endDate time.Time) (*dto.MemberAttendanceSummaryDTO, error)
	GetDailySummary(ctx context.Context, tq *my_queries.Query, date time.Time) (*dto.DailySummaryDTO, error)
	GetAttendanceTrend(ctx context.Context, tq *my_queries.Query, startDate, endDate time.Time) (*dto.AttendanceTrendDTO, error)
	GetMemberDetailedReport(ctx context.Context, tq *my_queries.Query, memberID uuid.UUID, startDate, endDate time.Time) (*dto.MemberDetailedReportDTO, error)
}

type attendanceReportService struct{}

func NewAttendanceReportService() AttendanceReportService {
	return &attendanceReportService{}
}

func (s *attendanceReportService) GetMemberAttendanceSummary(
	ctx context.Context,
	tq *my_queries.Query,
	memberID uuid.UUID,
	startDate, endDate time.Time,
) (*dto.MemberAttendanceSummaryDTO, error) {
	// Get member details
	member, err := tq.Member.WithContext(ctx).Where(tq.Member.ID.Eq(memberID)).First()
	if err != nil {
		return nil, err
	}

	// Get attendance records for the period
	tA := tq.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(
		tA.MemberID.Eq(memberID),
		tA.Day.Gte(startDate),
		tA.Day.Lte(endDate),
	).Order(tA.Day).Find()
	if err != nil {
		return nil, err
	}

	// Calculate statistics
	presentDays := 0
	absentDays := 0
	lateDays := 0
	earlyLeaveDays := 0
	var lastCheckIn *time.Time

	expectedCheckInTime := parseTimeString(member.ExpectedCheckIn)   // "09:00"
	expectedCheckOutTime := parseTimeString(member.ExpectedCheckOut) // "17:00"

	for _, record := range records {
		if record.CheckIn == nil {
			absentDays++
		} else {
			presentDays++
			lastCheckIn = record.CheckIn

			// Check if late (after expected check-in)
			if expectedCheckInTime != nil && record.CheckIn.Hour() > expectedCheckInTime.Hour() ||
				(record.CheckIn.Hour() == expectedCheckInTime.Hour() && record.CheckIn.Minute() > expectedCheckInTime.Minute()) {
				lateDays++
			}

			// Check if early leave (before expected check-out)
			if record.CheckOut != nil && expectedCheckOutTime != nil {
				if record.CheckOut.Hour() < expectedCheckOutTime.Hour() ||
					(record.CheckOut.Hour() == expectedCheckOutTime.Hour() && record.CheckOut.Minute() < expectedCheckOutTime.Minute()) {
					earlyLeaveDays++
				}
			}
		}
	}

	totalWorkDays := len(records)
	attendanceRate := 0.0
	if totalWorkDays > 0 {
		attendanceRate = (float64(presentDays) / float64(totalWorkDays)) * 100
	}

	return &dto.MemberAttendanceSummaryDTO{
		MemberID:       memberID.String(),
		MemberName:     member.Name,
		TotalWorkDays:  totalWorkDays,
		PresentDays:    presentDays,
		AbsentDays:     absentDays,
		LateDays:       lateDays,
		EarlyLeaveDays: earlyLeaveDays,
		AttendanceRate: attendanceRate,
		LastCheckIn:    lastCheckIn,
		StartDate:      startDate,
		EndDate:        endDate,
	}, nil
}

func (s *attendanceReportService) GetDailySummary(
	ctx context.Context,
	tq *my_queries.Query,
	date time.Time,
) (*dto.DailySummaryDTO, error) {
	tA := tq.AttendanceRecord
	tM := tq.Member

	// Get all attendance records for the date
	records, err := tA.WithContext(ctx).Where(tA.Day.Eq(date)).Find()
	if err != nil {
		return nil, err
	}

	// Get total members in organization
	members, err := tM.WithContext(ctx).Find()
	if err != nil {
		return nil, err
	}

	presentCount := 0
	absentCount := 0
	lateCount := 0

	for _, record := range records {
		if record.CheckIn == nil {
			absentCount++
		} else {
			presentCount++
			// Check if late (assuming 09:00 as standard check-in)
			if record.CheckIn.Hour() > 9 || (record.CheckIn.Hour() == 9 && record.CheckIn.Minute() > 0) {
				lateCount++
			}
		}
	}

	totalMembers := len(members)
	attendanceRate := 0.0
	if totalMembers > 0 {
		attendanceRate = (float64(presentCount) / float64(totalMembers)) * 100
	}

	return &dto.DailySummaryDTO{
		Date:           date,
		TotalMembers:   totalMembers,
		PresentMembers: presentCount,
		AbsentMembers:  absentCount,
		LateMembers:    lateCount,
		AttendanceRate: attendanceRate,
	}, nil
}

func (s *attendanceReportService) GetAttendanceTrend(
	ctx context.Context,
	tq *my_queries.Query,
	startDate, endDate time.Time,
) (*dto.AttendanceTrendDTO, error) {
	dailySummaries := make([]*dto.DailySummaryDTO, 0)

	// Iterate through each day in the range
	currentDate := startDate
	for currentDate.Before(endDate) || currentDate.Equal(endDate) {
		daySummary, err := s.GetDailySummary(ctx, tq, currentDate)
		if err != nil {
			log.Printf("Error getting daily summary for %s: %v", currentDate.Format("2006-01-02"), err)
		} else {
			dailySummaries = append(dailySummaries, daySummary)
		}
		currentDate = currentDate.AddDate(0, 0, 1)
	}

	// Calculate overall stats
	totalDays := len(dailySummaries)
	totalAttendanceRate := 0.0
	totalLate := 0
	totalEarlyLeave := 0
	var highestAttendanceDay *dto.DailySummaryDTO
	var lowestAttendanceDay *dto.DailySummaryDTO

	for _, day := range dailySummaries {
		totalAttendanceRate += day.AttendanceRate
		totalLate += day.LateMembers

		if highestAttendanceDay == nil || day.AttendanceRate > highestAttendanceDay.AttendanceRate {
			highestAttendanceDay = day
		}
		if lowestAttendanceDay == nil || day.AttendanceRate < lowestAttendanceDay.AttendanceRate {
			lowestAttendanceDay = day
		}
	}

	var highestAttender string
	var lowestAttender string
	if highestAttendanceDay != nil {
		highestAttender = highestAttendanceDay.Date.Format("2006-01-02")
	}
	if lowestAttendanceDay != nil {
		lowestAttender = lowestAttendanceDay.Date.Format("2006-01-02")
	}

	avgAttendanceRate := 0.0
	avgLateDays := 0.0
	if totalDays > 0 {
		avgAttendanceRate = totalAttendanceRate / float64(totalDays)
		avgLateDays = float64(totalLate) / float64(totalDays)
	}

	return &dto.AttendanceTrendDTO{
		StartDate:      startDate,
		EndDate:        endDate,
		TotalDays:      totalDays,
		DailySummaries: dailySummaries,
		OverallStats: &dto.OverallStatsDTO{
			TotalMembers:      0,
			AvgAttendanceRate: avgAttendanceRate,
			AvgLateDays:       avgLateDays,
			AvgEarlyLeaveDays: float64(totalEarlyLeave) / float64(totalDays),
			HighestAttender:   highestAttender,
			LowestAttender:    lowestAttender,
		},
	}, nil
}

func (s *attendanceReportService) GetMemberDetailedReport(
	ctx context.Context,
	tq *my_queries.Query,
	memberID uuid.UUID,
	startDate, endDate time.Time,
) (*dto.MemberDetailedReportDTO, error) {
	// Get member
	member, err := tq.Member.WithContext(ctx).Where(tq.Member.ID.Eq(memberID)).First()
	if err != nil {
		return nil, err
	}

	// Get summary
	summary, err := s.GetMemberAttendanceSummary(ctx, tq, memberID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Get recent records (last 10)
	tA := tq.AttendanceRecord
	records, err := tA.WithContext(ctx).Where(
		tA.MemberID.Eq(memberID),
		tA.Day.Gte(startDate),
		tA.Day.Lte(endDate),
	).Order(tA.Day.Desc()).Limit(10).Find()
	if err != nil {
		return nil, err
	}

	recentRecords := make([]*dto.AttendanceRecordDTO, 0)
	for _, record := range records {
		recentRecords = append(recentRecords, &dto.AttendanceRecordDTO{
			ID:       record.ID.String(),
			MemberID: record.MemberID.String(),
			CheckIn:  record.CheckIn,
			CheckOut: record.CheckOut,
			Day:      record.Day,
			Status:   record.Status,
		})
	}

	return &dto.MemberDetailedReportDTO{
		MemberID:         member.ID.String(),
		MemberName:       member.Name,
		MemberEmail:      member.Email,
		Department:       member.Department,
		ExpectedCheckIn:  member.ExpectedCheckIn,
		ExpectedCheckOut: member.ExpectedCheckOut,
		Summary:          summary,
		RecentRecords:    recentRecords,
	}, nil
}

// Helper function to parse time string like "09:00"
func parseTimeString(timeStr string) *time.Time {
	if timeStr == "" {
		return nil
	}
	t, err := time.Parse("15:04", timeStr)
	if err != nil {
		return nil
	}
	return &t
}
