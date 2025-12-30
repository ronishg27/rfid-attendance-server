package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/ronishg27/rfid_attendance/handlers/dto"
	"github.com/ronishg27/rfid_attendance/internal/my_queries"
	"github.com/ronishg27/rfid_attendance/internal/services"
	"github.com/ronishg27/rfid_attendance/repo"
	"github.com/ronishg27/rfid_attendance/utils"
)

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

func RegisterNewMemberHandler(memberService services.MemberService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the tenant query from the context
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		// get member data from request

		var member dto.RegisterMemberDTO
		if err := c.ShouldBindJSON(&member); err != nil {
			c.JSON(400, gin.H{"error": err.Error(), "status": false})
			return
		}

		// explicitly checking if the rfid does not exist
		if exists, err := memberService.GetMemberByRFID(c.Request.Context(), tq, member.RFIDUID); err != nil && exists != nil {
			c.JSON(400, gin.H{"error": "RFID already exists", "status": false})
			return
		}

		userUUID := utils.GetUserUuid(c)
		log.Println("createdBy: ", userUUID)
		member.CreatedById = userUUID
		newMember, err := memberService.RegisterMember(c.Request.Context(), tq, member, member.OrganizationId)

		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to Save member", "status": false})
			return
		}

		c.JSON(201, gin.H{"message": "Member Saved successfully", "member": newMember, "status": true})
	}
}

func GetAllMembers(memberRepo repo.MemberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the tenant query from the context
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		members, err := memberRepo.GetAllOrgMembers(c.Request.Context(), tq)
		if err != nil {
			c.JSON(500, gin.H{"error": "Failed to fetch members", "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"members": members,
			"message": "Members fetched successfully",
			"count":   len(members),
			"status":  true,
		})
	}

}

func GetMemberByID(memberRepo repo.MemberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the tenant query from the context
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		// Get the member ID from the URL parameters
		memberID := c.Param("id")

		// Validate the member ID
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid member ID", "status": false, "error": err.Error()})
			return
		}

		member, err := memberRepo.GetMemberByID(c.Request.Context(), tq, memberUUID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "Member not found", "status": false, "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"member":  member,
			"message": "Member fetched successfully",
			"status":  true,
		})
	}
}

func UpdateMember(memberRepo repo.MemberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the tenant query from the context
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		// Get the member ID from the URL parameters
		memberID := c.Param("id")

		// Validate the member ID
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid member ID", "status": false, "error": err.Error()})
			return
		}

		// Get the existing member
		member, err := memberRepo.GetMemberByID(c.Request.Context(), tq, memberUUID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"message": "Member not found", "error": err.Error(), "status": false})
			return
		}

		// Bind the updated member data from the request
		if err := c.ShouldBindJSON(&member); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "message": "Invalid member payload", "status": false})
			return
		}

		// Save the updated member
		err = memberRepo.UpdateMember(c.Request.Context(), tq, member)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update member", "error": err.Error(), "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"member":  member,
			"message": "Member updated successfully",
			"status":  true,
		})
	}
}

// DeleteMember handles the deletion of a member
func DeleteMember(memberRepo repo.MemberRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the tenant query from the context
		tq := c.MustGet("tenantQ").(*my_queries.Query)

		// Get the member ID from the URL parameters
		memberID := c.Param("id")

		// Validate the member ID
		memberUUID, err := utils.StringToUUID(memberID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid member ID", "status": false, "error": err.Error()})
			return
		}

		// Delete the member
		err = memberRepo.DeleteMember(c.Request.Context(), tq, memberUUID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to delete member", "error": err.Error(), "status": false})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Member deleted successfully", "status": true})
	}
}
