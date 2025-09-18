package people

import (
	"net/http"
	"backend/models/people"
	"backend/utils"

	"github.com/gin-gonic/gin"
)


func CreateVIP(c *gin.Context) {
	var input people.VIPInput

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	vip := people.VIP{
		Name:        input.Name,
		Designation: input.Designation,
		Rank: input.Rank,
	}

	if err := utils.DB.Create(&vip).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create VIP"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "VIP created successfully",
		"vip":     vip,
	})
}


func ListVIPS(c *gin.Context) {
	var vips []people.VIP
	
	if err := utils.DB.Find(&vips).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch VIPs"})
		return
	}	

	c.JSON(http.StatusOK, gin.H{
		"vips": vips,
	})
}


func GetVIP(c *gin.Context) {
	id := c.Param("id")
	var vip people.VIP

	if err := utils.DB.First(&vip, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VIP not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"vip": vip,
	})
}

func DeleteVIP(c *gin.Context) {
	id := c.Param("id")
	var vip people.VIP

	if err := utils.DB.First(&vip, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VIP not found"})
		return
	}

	if err := utils.DB.Delete(&vip).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete VIP"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "VIP deleted successfully",
	})
}


func UpdateVIP(c *gin.Context) {
	id := c.Param("id")
	var vip people.VIP

	if err := utils.DB.First(&vip, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "VIP not found"})
		return
	}

	var input people.VIPInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	vip.Name = input.Name
	vip.Designation = input.Designation
	vip.Rank = input.Rank

	if err := utils.DB.Save(&vip).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update VIP"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "VIP updated successfully",
		"vip":     vip,
	})
}	


