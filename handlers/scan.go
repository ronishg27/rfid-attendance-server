package handlers

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/config"
	"github.com/ronishg27/rfid_attendance/internal/db"
)

func HandleRFIDScan(c *gin.Context) {
	// get tenant schema
	tenantSchema := c.Query("tenant_schema")
	rfid := c.Query("rfid")
	q := db.NewQueries(config.DB)
	tq, err := q.Tenant(config.DB, tenantSchema)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to get tenant queries"})
		return
	}
	log.Println(rfid)
	m, e := tq.Member.Where(tq.Member.RFIDUID.Eq(rfid)).First()
	if e != nil {
		c.JSON(404, gin.H{"error": "member not found"})
		return
	}
	log.Println(m)
	c.JSON(200, gin.H{"message": "RFID scan received", "member": m})
}
