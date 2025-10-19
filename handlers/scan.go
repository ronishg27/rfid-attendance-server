package handlers

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/db"
)

func HandleRFIDScan(q *db.Queries) gin.HandlerFunc {
	return func(c *gin.Context) {
		// get tenant schema
		tenantSchema := c.Query("tenant_schema")
		rfid := c.Query("rfid")
		tq, err := q.Tenant(q.DB, tenantSchema)
		if err != nil {
			c.JSON(500, gin.H{"message": "failed to get tenant queries", "error": err.Error(), "status": false})
			return
		}
		log.Println(rfid)
		m, e := tq.Member.Where(tq.Member.RFIDUID.Eq(rfid)).First()
		if e != nil {
			c.JSON(404, gin.H{"message": "member not found"})
			return
		}
		log.Println(m)
		c.JSON(200, gin.H{"message": "RFID scan received", "member": m})
	}
}
