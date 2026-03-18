package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"leave-app/controllers"
	"leave-app/models"
	"leave-app/routes"
)

func main() {
	// --- Database Connection ---
	dsn := "host=db.gwswearfchqfddlkdmpr.supabase.co user=postgres password=LMSdatabase1@# dbname=postgres port=5432 sslmode=require"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Failed to connect to database:", err)
	}
	log.Println("✅ Database connected successfully!")
	controllers.DB = db // assign DB for controllers

	// --- Auto-migrate ---
	models.Migrate(db)

	// --- Create default admin ---
	var admin models.User
	if err := db.Where("role = ?", "admin").First(&admin).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			admin = models.User{
				Name:     "Admin",
				Email:    "admin@gmail.com",
				Role:     "admin",
				Password: "admin123",
			}
			db.Create(&admin)
			log.Println("✅ Default admin created")
		}
	} else {
		log.Println("ℹ️ Admin already exists")
	}

	// --- Initialize Gin ---
	r := gin.Default()

	// --- CORS Middleware ---
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"}, // include React dev port
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// --- Ping Route ---
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong!"})
	})

	// --- Routes ---
	routes.UserRoutes(r)
	routes.LeaveRoutes(r) 
	// routes.EmployeeRoutes(r) 

	// --- Debug: print all registered routes ---
	for _, route := range r.Routes() {
		log.Printf("%s %s", route.Method, route.Path)
	}

	// --- Start server ---
	log.Println("🚀 Server running on http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}