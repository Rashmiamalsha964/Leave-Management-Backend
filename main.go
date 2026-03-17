package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `json:"name"`
	Email string `json:"email" gorm:"unique"`
	Role  string `json:"role"`
}

func main() {

	dsn := "postgresql://postgres:LMSdatabase1@#@db.gwswearfchqfddlkdmpr.supabase.co:5432/postgres"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}

	// ✅ ADD THIS LINE
	log.Println("✅ Database connected successfully!")

	// Auto migrate
	err = db.AutoMigrate(&User{})
	if err != nil {
		log.Fatal("❌ Migration failed:", err)
	}

	log.Println("✅ Database migrated successfully!")

	// Gin server
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong! The server is running.",
		})
	})

	log.Println("🚀 Server running on http://localhost:8080")
	r.Run(":8080")
}