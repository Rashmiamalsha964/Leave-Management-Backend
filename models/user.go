package models

import "gorm.io/gorm"

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Role     string `json:"role"`     
	Password string `json:"password"` 
}

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&User{})
	
    db.AutoMigrate(&LeaveRequest{}) 
}
