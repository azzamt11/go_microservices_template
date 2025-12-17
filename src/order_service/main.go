package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/handler"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/order_service/repository"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func dbConnect() *gorm.DB {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta", host, port, user, password, dbname)

	for i := 0; i < 5; i++ {
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("Database connection established.")
			return db
		}
		log.Printf("Attempt %d: Failed to connect to database: %v. Retrying in 5 seconds...", i+1, err)
		time.Sleep(5 * time.Second)
	}
	log.Fatal("Failed to connect to database after multiple retries.")
	return nil
}

func main() {
	log.Println("STEP -1: Database connecting...")
	db := dbConnect()
	log.Println("STEP 0: Database connected.")

	//==================== Auto Migrate All Tables (FIX 1: Added Info and Accomodation) ====================
	err := db.AutoMigrate(
		&model.User{},
		&model.Order{},
		&model.Info{},         // Added for completeness
		&model.Accomodation{}, // Added for completeness
	)
	if err != nil {
		log.Fatal("Database migration failed:", err)
	}
	log.Println("STEP 1: Database migration complete.")

	// Initialize Repositories
	orderRepo := repository.NewOrderRepository(db)
	infoRepo := repository.NewInfoRepo(db)

	// Initialize Handlers
	orderHandler := handler.NewOrderHandler(orderRepo, infoRepo)

	// Setup Router
	r := mux.NewRouter()

	// Initialize Auth Components
	authRepo := repository.NewAuthRepository(db)
	authHandler := handler.NewAuthHandler(authRepo)

	// JWT Secret required
	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET is missing")
	}

	// Public Auth Routes
	r.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// Protected Routes Group
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(handler.AuthMiddleware)

	// -----------------------------------------------------------
	//  --- Order Endpoints (CRUD) ---
	// -----------------------------------------------------------
	protected.HandleFunc("/order/all", orderHandler.GetOrderAllPaginated).Methods("GET")
	protected.HandleFunc("/order", orderHandler.CreateOrder).Methods("POST")
	protected.HandleFunc("/order/detail/{id}", orderHandler.UpdateOrder).Methods("PUT")
	protected.HandleFunc("/order/detail/{id}", orderHandler.DeleteOrder).Methods("DELETE")
	protected.HandleFunc("/uploads/image", orderHandler.UploadImage).Methods("POST")
	protected.HandleFunc("/order/detail/{id}", orderHandler.GetOrderDetail).Methods("GET")

	// -----------------------------------------------------------
	//  --- NEW: Admin Protected Routes Group ---
	// -----------------------------------------------------------
	adminProtected := r.PathPrefix("/admin").Subrouter()
	// Admin routes require BOTH authentication and admin role check
	adminProtected.Use(handler.AuthMiddleware, handler.AdminMiddleware) // Apply two middlewares

	// Admin Endpoint: Gets ALL orders from all users: GET /admin/order/all
	adminProtected.HandleFunc("/order/all", orderHandler.GetOrderAllPaginatedAdmin).Methods("GET")

	// -----------------------------------------------------------
	//  --- Icon and Image Endpoints (Static File Server) ---
	// -----------------------------------------------------------
	fs := http.FileServer(http.Dir("/app/public/uploads"))
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", fs))
	r.PathPrefix("/icons/").Handler(http.StripPrefix("/icons/", http.FileServer(http.Dir("./public/icons"))))

	// -----------------------------------------------------------
	//  --- Info Endpoints ---
	// -----------------------------------------------------------
	// Public Routes (Read-only access for listing payment methods)
	r.HandleFunc("/info/all", orderHandler.GetAllInfosHandler).Methods("GET")
	r.HandleFunc("/info/detail/{id}", orderHandler.GetInfoDetailHandler).Methods("GET")

	// Protected Routes (FIX 2: Moved CUD to protected router)
	protected.HandleFunc("/info", orderHandler.CreateInfoHandler).Methods("POST")
	protected.HandleFunc("/info/{id}", orderHandler.UpdateInfoHandler).Methods("PUT")
	protected.HandleFunc("/info/{id}", orderHandler.DeleteInfoHandler).Methods("DELETE")

	c := cors.New(cors.Options{
		// Allow dashboard origins
		AllowedOrigins:   []string{"http://localhost:8089", "http://localhost:8088", "http://127.0.0.1:8089", "http://127.0.0.1:8088", "http://127.0.0.1:3000", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Order-Type", "Authorization"},
		AllowCredentials: true,
	})

	// Start Server
	handler := c.Handler(r)

	// Start Server
	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		log.Fatal("SERVICE_PORT is not set")
	}
	log.Printf("Order Service listening on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
