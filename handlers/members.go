package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ronishg27/rfid_attendance/internal/models/tenant"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
)

type MemberHandler struct {
	RFID             string `json:"rfid_uid" binding:"required"`
	Name             string `json:"name" binding:"required"`
	Email            string `json:"email" binding:"required,email"`
	Phone            string `json:"phone"`
	Role             string `json:"role"`
	Department       string `json:"department"`
	ExpectedCheckIn  string `json:"expected_checkin"`
	ExpectedCheckOut string `json:"expected_checkout"`
}

func RegisterNewMemberHandler(c *gin.Context) {

	// Get the tenant query from the context
	tq := c.MustGet("tenantQ").(*my_queries.Query)

	// get member data from request

	var member MemberHandler
	if err := c.ShouldBindJSON(&member); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// explicitly checking if the rfid does not exist
	if exists, err := tq.Member.WithContext(c).Where(tq.Member.RFIDUID.Eq(member.RFID)).First(); err != nil || exists != nil {
		c.JSON(400, gin.H{"error": "RFID already exists"})
		return
	}

	newMember := tenant.Member{
		RFIDUID:          member.RFID,
		Name:             member.Name,
		Email:            member.Email,
		Phone:            member.Phone,
		Role:             member.Role,
		Department:       member.Department,
		ExpectedCheckIn:  member.ExpectedCheckIn,
		ExpectedCheckOut: member.ExpectedCheckOut,
		CreatedByID:      c.GetString("user_id"),
	}

	if err := tq.Member.WithContext(c).Save(&newMember); err != nil {
		c.JSON(500, gin.H{"error": "Failed to Save member"})
		return
	}

	c.JSON(201, gin.H{"message": "Member Saved successfully", "member": newMember})
}

func GetAllMembers(c *gin.Context) {

	// Get the tenant query from the context
	tq := c.MustGet("tenantQ").(*my_queries.Query)

	members, err := tq.Member.WithContext(c).Find()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch members"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"members": members,
		"message": "Members fetched successfully",
	})

}

func GetMemberByID(c *gin.Context) {
	// Get the tenant query from the context
	tq := c.MustGet("tenantQ").(*my_queries.Query)

	// Get the member ID from the URL parameters
	memberID := c.Param("id")

	member, err := tq.Member.WithContext(c).Where(tq.Member.ID.Eq(memberID)).First()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Member not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"member":  member,
		"message": "Member fetched successfully",
	})
}

func UpdateMember(c *gin.Context) {
	// Get the tenant query from the context
	tq := c.MustGet("tenantQ").(*my_queries.Query)

	// Get the member ID from the URL parameters
	memberID := c.Param("id")

	// Get the existing member
	member, err := tq.Member.WithContext(c).Where(tq.Member.ID.Eq(memberID)).First()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Member not found"})
		return
	}

	// Bind the updated member data from the request
	if err := c.ShouldBindJSON(&member); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid member payload"})
		return
	}

	// Save the updated member
	err = tq.Member.WithContext(c).Save(member)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"member":  member,
		"message": "Member updated successfully",
	})
}

// DeleteMember handles the deletion of a member
func DeleteMember(c *gin.Context) {
	// Get the tenant query from the context
	tq := c.MustGet("tenantQ").(*my_queries.Query)

	// Get the member ID from the URL parameters
	memberID := c.Param("id")

	// Delete the member
	info, err := tq.Member.WithContext(c).Where(tq.Member.ID.Eq(memberID)).Delete()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member deleted successfully", "info": info})
}
