package models

import (
    "gorm.io/gorm"
)

type LeaveRequest struct {
    gorm.Model
    EmployeeName string `json:"name"`
    Email        string `json:"email"`
    DateRange    string `json:"date"`    
    Reason       string `json:"reason"`
    Status       string `json:"status"`  // Pending, Approved, Rejected
}

// Optional: set default status
func (lr *LeaveRequest) BeforeCreate(tx *gorm.DB) (err error) {
    if lr.Status == "" {
        lr.Status = "Pending"
    }
    return
}