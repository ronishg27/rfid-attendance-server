package dto

import "time"

// AttendanceRecordDTO - Response model for a single attendance record
type AttendanceRecordDTO struct {
	ID       string     `json:"id"`
	MemberID string     `json:"member_id"`
	CheckIn  *time.Time `json:"check_in,omitempty"`
	CheckOut *time.Time `json:"check_out,omitempty"`
	Day      time.Time  `json:"day"`
	Status   string     `json:"status"`
}

// MemberAttendanceSummaryDTO - Summary of a member's attendance
type MemberAttendanceSummaryDTO struct {
	MemberID       string     `json:"member_id"`
	MemberName     string     `json:"member_name"`
	TotalWorkDays  int        `json:"total_work_days"`
	PresentDays    int        `json:"present_days"`
	AbsentDays     int        `json:"absent_days"`
	LateDays       int        `json:"late_days"`
	EarlyLeaveDays int        `json:"early_leave_days"`
	AttendanceRate float64    `json:"attendance_rate"` // percentage
	LastCheckIn    *time.Time `json:"last_check_in,omitempty"`
	StartDate      time.Time  `json:"start_date"`
	EndDate        time.Time  `json:"end_date"`
}

// DailySummaryDTO - Summary of attendance for a specific day
type DailySummaryDTO struct {
	Date           time.Time `json:"date"`
	TotalMembers   int       `json:"total_members"`
	PresentMembers int       `json:"present_members"`
	AbsentMembers  int       `json:"absent_members"`
	LateMembers    int       `json:"late_members"`
	AttendanceRate float64   `json:"attendance_rate"` // percentage
}

// AttendanceTrendDTO - Attendance trends over a period
type AttendanceTrendDTO struct {
	StartDate      time.Time          `json:"start_date"`
	EndDate        time.Time          `json:"end_date"`
	TotalDays      int                `json:"total_days"`
	DailySummaries []*DailySummaryDTO `json:"daily_summaries"`
	OverallStats   *OverallStatsDTO   `json:"overall_stats"`
}

// OverallStatsDTO - Overall attendance statistics
type OverallStatsDTO struct {
	TotalMembers      int     `json:"total_members"`
	AvgAttendanceRate float64 `json:"avg_attendance_rate"` // percentage
	AvgLateDays       float64 `json:"avg_late_days"`
	AvgEarlyLeaveDays float64 `json:"avg_early_leave_days"`
	HighestAttender   string  `json:"highest_attender"`
	LowestAttender    string  `json:"lowest_attender"`
}

// MemberDetailedReportDTO - Detailed report for a single member
type MemberDetailedReportDTO struct {
	MemberID         string                      `json:"member_id"`
	MemberName       string                      `json:"member_name"`
	MemberEmail      string                      `json:"member_email"`
	Department       string                      `json:"department"`
	ExpectedCheckIn  string                      `json:"expected_check_in"`
	ExpectedCheckOut string                      `json:"expected_check_out"`
	Summary          *MemberAttendanceSummaryDTO `json:"summary"`
	RecentRecords    []*AttendanceRecordDTO      `json:"recent_records"`
}
