package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/handler"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/repository"
	"golang.org/x/crypto/bcrypt"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// dbConnect handles the database connection with retries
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

	//==================== Auto Migrate All Tables ====================
	err := db.AutoMigrate(
		&model.User{},
		&model.Package{},
		&model.Content{},
		&model.BankAccount{},
		&model.Accomodation{},
		&model.Itinerary{},
		&model.Like{},
		&model.Comment{},
	)
	if err != nil {
		log.Fatal("Database migration failed:", err)
	}
	log.Println("STEP 1: Database migration complete.")

	//==================== Seeding ====================
	// --- SuperAdmin Seeding ---
	email := "superadmin@binmahfudz.com"
	password := "1q2w3e4r5t6y7u8i9o0p!"
	phone := "081234567890"

	hashed, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if hashErr != nil {
		log.Fatal("Password hashing failed:", hashErr)
	}
	log.Println("STEP 2: Password hashed.")

	superAdminSeed := model.User{
		Name:         "Super Admin",
		Email:        email,
		PasswordHash: string(hashed),
		Role:         "SUPERADMIN",
		Phone:        phone,
	}

	var existing model.User
	err = db.Where("email = ?", email).First(&existing).Error
	log.Println("STEP 3: Checked for existing SuperAdmin.")

	switch err {
	case nil:
		log.Println("SuperAdmin already exists. Skipping seeding.")
	case gorm.ErrRecordNotFound:
		if err := db.Create(&superAdminSeed).Error; err != nil {
			log.Fatal("Failed to insert SuperAdmin:", err)
		}
		log.Println("SuperAdmin created successfully!")
		log.Printf("Login with: %s / %s\n", email, password)
	default:
		log.Fatal("Unexpected DB error checking SuperAdmin:", err)
	}
	// --- Admin Seeding ---
	adminEmail := "admin@binmahfudz.com"
	adminPassword := "Admin123!"
	adminPhone := "081111111111"

	hashedAdmin, hashErr := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if hashErr != nil {
		log.Fatal("Failed to hash Admin password:", hashErr)
	}

	adminSeed := model.User{
		Name:         "Admin",
		Email:        adminEmail,
		PasswordHash: string(hashedAdmin),
		Role:         "ADMIN",
		Phone:        adminPhone,
	}

	var existingAdmin model.User
	err = db.Where("email = ?", adminEmail).First(&existingAdmin).Error

	switch err {
	case nil:
		log.Println("Admin already exists — skipping seeding.")
	case gorm.ErrRecordNotFound:
		if err := db.Create(&adminSeed).Error; err != nil {
			log.Fatal("Failed to insert Admin:", err)
		}
		log.Println("Admin created successfully!")
		log.Printf("Admin Login → %s / %s\n", adminEmail, adminPassword)
	default:
		log.Fatal("Unexpected DB error checking Admin:", err)
	}
	// --- User Seeding ---
	userEmail := "user@binmahfudz.com"
	userPassword := "User123!"
	userPhone := "081111111111"

	hashedUser, hashErr := bcrypt.GenerateFromPassword([]byte(userPassword), bcrypt.DefaultCost)
	if hashErr != nil {
		log.Fatal("Failed to hash User password:", hashErr)
	}

	userSeed := model.User{
		Name:         "User",
		Email:        userEmail,
		PasswordHash: string(hashedUser),
		Role:         "USER",
		Phone:        userPhone,
	}

	var existingUser model.User
	err = db.Where("email = ?", userEmail).First(&existingUser).Error

	switch err {
	case nil:
		log.Println("User already exists — skipping seeding.")
	case gorm.ErrRecordNotFound:
		if err := db.Create(&userSeed).Error; err != nil {
			log.Fatal("Failed to insert User:", err)
		}
		log.Println("User created successfully!")
		log.Printf("User Login → %s / %s\n", userEmail, userPassword)
	default:
		log.Fatal("Unexpected DB error checking User:", err)
	}
	log.Println("Seeder done — continuing server startup...")
	//=============================================================

	// ==================== Directory Check (The Fix) ====================
	// These paths must exist before http.FileServer is initialized,
	// especially when using new Docker volume mounts.
	const uploadDir = "/app/public/uploads"
	const videoDir = "/app/public/videos"
	const iconsDir = "public/icons"

	// Create the upload directories
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("FATAL: Failed to ensure upload directory %s: %v", uploadDir, err)
	}
	if err := os.MkdirAll(videoDir, 0755); err != nil {
		log.Fatalf("FATAL: Failed to ensure video directory %s: %v", videoDir, err)
	}
	// Create the icons directory
	if err := os.MkdirAll(iconsDir, 0755); err != nil {
		log.Fatalf("FATAL: Failed to ensure icons directory %s: %v", iconsDir, err)
	}
	log.Println("STEP 4: Upload and static directories ensured.")
	//=============================================================

	// Initialize Repositories
	packageRepo := repository.NewPackageRepository(db)
	bankAccountRepo := repository.NewBankAccountRepo(db)
	accomodationRepo := repository.NewAccomodationRepo(db)
	itineraryRepo := repository.NewItineraryRepo(db)
	contentRepo := repository.NewContentRepository(db)

	// Initialize Handlers
	contentHandler := handler.NewContentHandler(packageRepo, bankAccountRepo, accomodationRepo, itineraryRepo, contentRepo)

	// Setup Router
	r := mux.NewRouter()

	// --- Public Endpoints (Home & Content) ---
	r.HandleFunc("/home/all", contentHandler.GetHomeData).Methods("GET")
	r.HandleFunc("/content/all", contentHandler.GetContentAllPaginated).Methods("GET")

	// --- Auth Setup ---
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
	// 	--- Package Endpoints (CRUD) ---
	// -----------------------------------------------------------
	r.HandleFunc("/package/all", contentHandler.GetPackageAllPaginated).Methods("GET")
	protected.HandleFunc("/package", contentHandler.CreatePackage).Methods("POST")
	protected.HandleFunc("/package/detail/{id}", contentHandler.UpdatePackage).Methods("PUT")
	protected.HandleFunc("/package/detail/{id}", contentHandler.DeletePackage).Methods("DELETE")
	protected.HandleFunc("/uploads/image", contentHandler.UploadImage).Methods("POST")
	protected.HandleFunc("/uploads/video", contentHandler.UploadVideo).Methods("POST")
	r.HandleFunc("/package/detail/{id}", contentHandler.GetPackageDetail).Methods("GET")

	// -----------------------------------------------------------
	// 	--- Icon and Image Endpoints (Static Files) ---
	// -----------------------------------------------------------
	// The paths here now reliably exist because of the STEP 4 check above.
	uploadFS := http.FileServer(http.Dir("/app/public/uploads"))
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", uploadFS))

	videoFS := http.FileServer(http.Dir("/app/public/videos"))
	r.PathPrefix("/videos/").Handler(http.StripPrefix("/videos/", videoFS))

	r.PathPrefix("/icons/").Handler(http.StripPrefix("/icons/", http.FileServer(http.Dir("./public/icons"))))
	// -----------------------------------------------------------
	// 	--- Bank Account Endpoints (CRUD) ---
	// -----------------------------------------------------------
	r.HandleFunc("/bank-account/all", contentHandler.GetAllBankAccountsHandler).Methods("GET")
	protected.HandleFunc("/bank-account", contentHandler.CreateBankAccountHandler).Methods("POST")
	r.HandleFunc("/bank-account/detail/{id}", contentHandler.GetBankAccountDetailHandler).Methods("GET")
	protected.HandleFunc("/bank-account/{id}", contentHandler.UpdateBankAccountHandler).Methods("PUT")
	protected.HandleFunc("/bank-account/{id}", contentHandler.DeleteBankAccountHandler).Methods("DELETE")

	// -----------------------------------------------------------
	// 	--- Content Endpoints (Likes/Comments - Example Protected) ---
	// -----------------------------------------------------------
	r.HandleFunc("/content/all", contentHandler.GetContentAllPaginated).Methods("GET")
	protected.HandleFunc("/content", contentHandler.CreateContent).Methods("POST")
	protected.HandleFunc("/content/detail/{id}", contentHandler.GetContentDetail).Methods("GET")
	protected.HandleFunc("/content/detail/{id}", contentHandler.UpdateContent).Methods("PUT")
	protected.HandleFunc("/content/detail/{id}", contentHandler.DeleteContent).Methods("DELETE")

	protected.HandleFunc("/content/{id}/like", contentHandler.CreateLikeHandler).Methods("POST")
	protected.HandleFunc("/content/{contentId}/like/{userId}", contentHandler.DeleteLikeHandler).Methods("DELETE")

	protected.HandleFunc("/content/{id}/comment", contentHandler.CreateCommentHandler).Methods("POST")
	protected.HandleFunc("/content/comment/{id}", contentHandler.UpdateCommentHandler).Methods("PUT")
	protected.HandleFunc("/content/comment/{id}", contentHandler.DeleteCommentHandler).Methods("DELETE")

	// -----------------------------------------------------------
	// --- SUPERADMIN ONLY Endpoints ---
	// This uses AuthMiddleware (already applied to `protected` router) and then
	// RoleCheckMiddleware to enforce SUPERADMIN.
	// -----------------------------------------------------------
	superAdminRouter := r.PathPrefix("/superadmin").Subrouter()
	superAdminRouter.Use(handler.AuthMiddleware)
	superAdminRouter.Handle("/promote-user", handler.RoleCheckMiddleware(
		[]model.Role{model.RoleSuperAdmin}, // Only allow SUPERADMIN
		http.HandlerFunc(authHandler.PromoteUser),
	)).Methods("POST")
	superAdminRouter.Handle("/users/all", handler.RoleCheckMiddleware(
		[]model.Role{model.RoleSuperAdmin}, // Only allow SUPERADMIN
		http.HandlerFunc(authHandler.GetAllUsers),
	)).Methods("GET")

	c := cors.New(cors.Options{
		// Allow dashboard origins
		AllowedOrigins:   []string{"http://localhost:8089", "http://localhost:8088", "http://127.0.0.1:8089", "http://127.0.0.1:8088", "http://127.0.0.1:3000", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	// Start Server
	handler := c.Handler(r)

	port := os.Getenv("SERVICE_PORT")
	if port == "" {
		log.Fatal("SERVICE_PORT is not set")
	}
	log.Printf("Content Service listening on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
