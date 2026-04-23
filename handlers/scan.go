package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/db"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/internal/services"
)

func HandleRFIDScan(q *db.Queries, attendanceSvc services.AttendanceService, scanLogSvc services.ScanLogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// extract tenant schema and rfid from query params
		tenantSchema := c.Query("tenant_schema")
		rfid := c.Query("rfid")

		if tenantSchema == "" || rfid == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "tenant_schema and rfid are required query parameters"})
			return
		}

		tq, tx, err := q.Tenant(tenantSchema)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to get tenant queries",
				"error":   err.Error(),
				"status":  false,
			})
			return
		}

		log.Println(rfid)

		scanTime := time.Now()

		// lookup member by rfid
		member, e := tq.Member.
			Where(tq.Member.RFIDUID.Eq(rfid)).
			First()
		if e != nil {
			// log the unrecognized scan
			if logErr := scanLogSvc.LogScan(c.Request.Context(), tq, rfid, scanTime, c.ClientIP(), false); logErr != nil {
				log.Printf("Failed to log unrecognized scan: %v", logErr)
			}
			c.JSON(http.StatusNotFound, gin.H{
				"status":  false,
				"message": "member not found",
			})
			return
		}

		// process attendance scan
		attendanceRecord, scanResult, err := attendanceSvc.ProcessScan(
			c.Request.Context(),
			tq,
			member.ID,
			scanTime,
			time.Local, // TODO: use org timezone
		)

		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  false,
				"message": "failed to process scan",
				"error":   err.Error(),
			})
			return
		}

		// log successful scan
		if logErr := scanLogSvc.LogScan(c.Request.Context(), tq, rfid, scanTime, c.ClientIP(), true); logErr != nil {
			log.Printf("Failed to log recognized scan: %v", logErr)
		}

		tx.Commit()
		c.JSON(http.StatusOK, gin.H{
			"message":   "RFID scan received",
			"member_id": member.ID,
			"scan_type": scanResult,
			"status":    true,
			"record_id": attendanceRecord.ID,
			"timestamp": scanTime,
		})
	}
}

func GetAllScanLogs(q *db.Queries, scanLogSvc services.ScanLogService) gin.HandlerFunc {
	return func(c *gin.Context) {
		/*
			c.Set("tenantQ", tenantQ)
			c.Set("tenantID", org.ID)
			c.Set("tenantSchema", org.Schema)*/

		tq := c.MustGet("tenantQ").(*my_queries.Query)

		tenantSchema := c.Query("tenant_schema")
		if tenantSchema == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "tenant_schema is a required query parameter"})
			return
		}
		// _, tx, err := q.Tenant(tenantSchema)

		// if err != nil {
		// 	c.JSON(http.StatusInternalServerError, gin.H{
		// 		"message": "failed to get tenant queries",
		// 		"error":   err.Error(),
		// 		"status":  false,
		// 	})
		// 	return
		// }
		// defer tx.Rollback()

		scanLogs, err := scanLogSvc.FetchAllScanLog(c, tq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "failed to fetch scan logs",
				"error":   err.Error(),
				"status":  false,
			})
			return
		}
		// tx.Commit()
		c.JSON(http.StatusOK, gin.H{
			"status":   true,
			"scanLogs": scanLogs,
		})

	}
}
