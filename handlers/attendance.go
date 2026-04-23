package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/internal/services"
	"github.com/ronishg27/rfid_attendance/repo"
	"github.com/ronishg27/rfid_attendance/utils"
)

func GetAttendanceByDateRange(attendanceRepo repo.AttendanceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		// Get query parameters
		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")

		if startDateStr == "" || endDateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "start_date and end_date query parameters are required (format: 2006-01-02)",
			})
			return
		}

		// Parse dates
		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid start_date format (use: 2006-01-02)",
				"error":   err.Error(),
			})
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid end_date format (use: 2006-01-02)",
				"error":   err.Error(),
			})
			return
		}

		records, err := attendanceRepo.GetAttendanceByDateRange(c.Request.Context(), tq, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to fetch attendance records",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Attendance records retrieved successfully",
			"count":   len(records),
			"records": records,
		})
	}
}

func GetAttendanceByMember(attendanceRepo repo.AttendanceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		memberID := c.Param("member_id")
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid member ID",
				"error":   err.Error(),
			})
			return
		}

		// Check for optional date range
		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")

		if startDateStr != "" && endDateStr != "" {
			startDate, err := time.Parse("2006-01-02", startDateStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  false,
					"message": "Invalid start_date format (use: 2006-01-02)",
				})
				return
			}

			endDate, err := time.Parse("2006-01-02", endDateStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  false,
					"message": "Invalid end_date format (use: 2006-01-02)",
				})
				return
			}

			attendanceRecords, err := attendanceRepo.GetAttendanceByMemberAndDateRange(c.Request.Context(), tq, memberUUID, startDate, endDate)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"status":  false,
					"message": "Failed to fetch attendance records",
					"error":   err.Error(),
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"status":  true,
				"message": "Attendance records retrieved successfully",
				"count":   len(attendanceRecords),
				"records": attendanceRecords,
			})
			return
		}

		// Get all attendance records for member
		attendanceRecords, err := attendanceRepo.GetAttendanceByMember(c.Request.Context(), tq, memberUUID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to fetch attendance records",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Attendance records retrieved successfully",
			"count":   len(attendanceRecords),
			"records": attendanceRecords,
		})
	}
}

func GetAttendanceByDate(attendanceRepo repo.AttendanceRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		dateStr := c.Query("date")
		if dateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "date query parameter is required (format: 2006-01-02)",
			})
			return
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid date format (use: 2006-01-02)",
				"error":   err.Error(),
			})
			return
		}

		records, err := attendanceRepo.GetAttendanceByDate(c.Request.Context(), tq, date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to fetch attendance records",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Attendance records retrieved successfully",
			"count":   len(records),
			"records": records,
		})
	}
}

// GetMemberAttendanceSummary returns attendance summary for a specific member
func GetMemberAttendanceSummary(reportSvc services.AttendanceReportService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		memberID := c.Param("member_id")
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid member ID",
				"error":   err.Error(),
			})
			return
		}

		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")

		if startDateStr == "" || endDateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "start_date and end_date query parameters are required (format: 2006-01-02)",
			})
			return
		}

		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid start_date format (use: 2006-01-02)",
			})
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid end_date format (use: 2006-01-02)",
			})
			return
		}

		summary, err := reportSvc.GetMemberAttendanceSummary(c.Request.Context(), tq, memberUUID, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to generate attendance summary",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Attendance summary retrieved successfully",
			"summary": summary,
		})
	}
}

// GetDailySummary returns attendance summary for a specific date
func GetDailySummary(reportSvc services.AttendanceReportService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		dateStr := c.Query("date")
		if dateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "date query parameter is required (format: 2006-01-02)",
			})
			return
		}

		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid date format (use: 2006-01-02)",
			})
			return
		}

		summary, err := reportSvc.GetDailySummary(c.Request.Context(), tq, date)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to generate daily summary",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Daily summary retrieved successfully",
			"summary": summary,
		})
	}
}

// GetAttendanceTrend returns attendance trends over a date range
func GetAttendanceTrend(reportSvc services.AttendanceReportService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")

		if startDateStr == "" || endDateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "start_date and end_date query parameters are required (format: 2006-01-02)",
			})
			return
		}

		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid start_date format (use: 2006-01-02)",
			})
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid end_date format (use: 2006-01-02)",
			})
			return
		}

		trend, err := reportSvc.GetAttendanceTrend(c.Request.Context(), tq, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to generate attendance trend",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Attendance trend retrieved successfully",
			"data":    trend,
		})
	}
}

// GetMemberDetailedReport returns detailed report for a member
func GetMemberDetailedReport(reportSvc services.AttendanceReportService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		memberID := c.Param("member_id")
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid member ID",
				"error":   err.Error(),
			})
			return
		}

		startDateStr := c.Query("start_date")
		endDateStr := c.Query("end_date")

		if startDateStr == "" || endDateStr == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "start_date and end_date query parameters are required (format: 2006-01-02)",
			})
			return
		}

		startDate, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid start_date format (use: 2006-01-02)",
			})
			return
		}

		endDate, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  false,
				"message": "Invalid end_date format (use: 2006-01-02)",
			})
			return
		}

		report, err := reportSvc.GetMemberDetailedReport(c.Request.Context(), tq, memberUUID, startDate, endDate)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "Failed to generate detailed report",
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  true,
			"message": "Detailed report retrieved successfully",
			"report":  report,
		})
	}
}
