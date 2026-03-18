package routes

import (
    "leave-app/controllers"
    "github.com/gin-gonic/gin"
)

func LeaveRoutes(r *gin.Engine) {
    leaveGroup := r.Group("/leave")
    {
        leaveGroup.POST("/request", controllers.CreateLeaveRequest)         
        leaveGroup.GET("/requests", controllers.GetLeaveRequests)          
        leaveGroup.PUT("/update-status/:id", controllers.UpdateLeaveStatus) 
    }
}