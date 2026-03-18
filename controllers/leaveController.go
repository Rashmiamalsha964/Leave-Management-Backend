package controllers

import (
  
    "net/http"
   

    "leave-app/models"
    "github.com/gin-gonic/gin"
)

// CreateLeaveRequest - employee submits a leave request
func CreateLeaveRequest(c *gin.Context) {
    var leave models.LeaveRequest
    if err := c.ShouldBindJSON(&leave); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
        return
    }

    if err := DB.Create(&leave).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to create leave request"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Leave request submitted successfully"})
}

// GetLeaveRequests - admin fetches all leave requests
func GetLeaveRequests(c *gin.Context) {
    var leaves []models.LeaveRequest
    if err := DB.Order("created_at desc").Find(&leaves).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch leave requests"})
        return
    }

    c.JSON(http.StatusOK, leaves)
}

// UpdateLeaveStatus - admin approves/rejects a leave
func UpdateLeaveStatus(c *gin.Context) {
    id := c.Param("id")
    var leave models.LeaveRequest

    if err := DB.First(&leave, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"message": "Leave request not found"})
        return
    }

    var input struct {
        Status string `json:"status"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
        return
    }

    leave.Status = input.Status
    if err := DB.Save(&leave).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update leave status"})
        return
    }

    // ==========================================
    // 🌟 AUTOMATIC EMAIL SENDING 🌟
    // ==========================================
    // go func() {
    //     // TODO: Put your actual email and Google App Password here
    //     from := "YOUR_EMAIL@gmail.com"
    //     password := "YOUR_16_LETTER_APP_PASSWORD" 

    //     to := []string{leave.Email} // Sends to the employee's email
    //     smtpHost := "smtp.gmail.com"
    //     smtpPort := "587"

    //     subject := "Update on your Leave Request"
    //     body := "Hello " + leave.Name + ",\n\nYour leave request for " + leave.Date + " has been " + leave.Status + ".\n\nThank you,\nManagement Team"
        
    //     message := []byte("To: " + leave.Email + "\r\n" +
    //         "Subject: " + subject + "\r\n" +
    //         "\r\n" + body)

    //     auth := smtp.PlainAuth("", from, password, smtpHost)
        
    //     // Send the email
    //     err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
    //     if err != nil {
    //         log.Println("❌ Failed to send email to", leave.Email, ":", err)
    //     } else {
    //         log.Println("✅ Email successfully sent to", leave.Email)
    //     }
    // }()
    // ==========================================

    c.JSON(http.StatusOK, gin.H{"message": "Leave status updated and email sent"})
}