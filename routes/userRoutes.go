package routes

import (
	"github.com/gin-gonic/gin"
	"leave-app/controllers"
)

func UserRoutes(r *gin.Engine) {
	r.POST("/login", controllers.Login)
	r.POST("/create-employee", controllers.CreateEmployee)
	r.GET("/employees", controllers.GetEmployees)
	r.DELETE("/employees/:id", controllers.DeleteEmployee) 
	r.GET("/employees/:id", controllers.GetEmployeeByID)
}