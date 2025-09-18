package routes

import (
	"backend/controllers/people"
	"github.com/gin-gonic/gin"
)

func PeopleRoutes(r *gin.Engine) {
	peopleRoute := r.Group("/api/people")
	{
		peopleRoute.POST("/employees", people.CreateEmployee)
		peopleRoute.GET("/employees", people.ListEmployees)
		peopleRoute.GET("/employees/:id", people.GetEmployee)
		peopleRoute.PUT("/employees/:id", people.UpdateEmployee)
		peopleRoute.DELETE("/employees/:id", people.DeleteEmployee)


		peopleRoute.POST("/vips", people.CreateVIP)
		peopleRoute.GET("/vips", people.ListVIPS)
		peopleRoute.GET("/vips/:id", people.GetVIP)
		peopleRoute.PUT("/vips/:id", people.UpdateVIP)
		peopleRoute.DELETE("/vips/:id", people.DeleteVIP)

	}
}