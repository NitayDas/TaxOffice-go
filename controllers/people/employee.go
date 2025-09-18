package people

import (
	"net/http"
	"backend/models/people"
	"backend/utils"

	"github.com/gin-gonic/gin"
)

func CreateEmployee(c *gin.Context) {
	var input people.EmployeeInput

	// Bind JSON input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	employee := people.Employee{
        Name:          input.Name,
        Designation:   input.Designation,
        Email:         input.Email,
        PhoneOffice:   input.PhoneOffice,
        PhonePersonal: input.PhonePersonal,
        Office:        input.Office,
        Photo:         input.Photo,
        Priority:      input.Priority,
    }

	if err := utils.DB.Create(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create employee"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message":  "Employee created successfully",
		"employee": employee,
	})
}



func ListEmployees(c *gin.Context) {
	var employees []people.Employee

	if err := utils.DB.Find(&employees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch employees"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"employees": employees,
	})	
}


func GetEmployee(c *gin.Context) {
	id := c.Param("id")
	var employee people.Employee
	
	if err := utils.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}		

	c.JSON(http.StatusOK, gin.H{
		"employee": employee,
	})

}


func UpdateEmployee(c *gin.Context) {
	id := c.Param("id")
	var employee people.Employee

	if err := utils.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	var input people.EmployeeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	updated := people.Employee{
        Name:          input.Name,
        Designation:   input.Designation,
        Email:         input.Email,
        PhoneOffice:   input.PhoneOffice,
        PhonePersonal: input.PhonePersonal,
        Office:        input.Office,
        Photo:         input.Photo,
        Priority:      input.Priority,
    }


	if err := utils.DB.Model(&employee).Updates(updated).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not update employee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Employee updated successfully",
		"employee": employee,
	})
}


func DeleteEmployee(c *gin.Context) {
	id := c.Param("id")
	var employee people.Employee

	if err := utils.DB.First(&employee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	if err := utils.DB.Delete(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not delete employee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Employee deleted successfully",
	})
}