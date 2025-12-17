package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/model"
	"github.com/Nusa-Persada-Gemilang/bin_mahfudz/bin_mahfudz_backend/src/main_service/repository"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

// ContentHandler holds the repository dependencies
type ContentHandler struct {
	PackageRepo      repository.PackageRepository
	BankAccountRepo  repository.BankAccountRepository
	AccomodationRepo repository.AccomodationRepository
	ItineraryRepo    repository.ItineraryRepository
	ContentRepo      repository.ContentRepository
}

// NewContentHandler creates a new handler instance
func NewContentHandler(pcgRepo repository.PackageRepository, bnkAccRepo repository.BankAccountRepository, accRepo repository.AccomodationRepository, itRepo repository.ItineraryRepository, cntRepo repository.ContentRepository) *ContentHandler {
	return &ContentHandler{
		PackageRepo:      pcgRepo,
		BankAccountRepo:  bnkAccRepo,
		AccomodationRepo: accRepo,
		ItineraryRepo:    itRepo,
		ContentRepo:      cntRepo,
	}
}

// Helper to write JSON response
func writeJSONResponse(w http.ResponseWriter, code int, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	// Use the comprehensive APIResponse structure
	response := model.APIResponse{
		Data:    data,
		Message: message,
		Code:    code,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, `{"message": "Error encoding response"}`, http.StatusInternalServerError)
	}
}

// --- 1. GET /home/all: Complex Nested Response ---

func (h *ContentHandler) GetHomeData(w http.ResponseWriter, r *http.Request) {
	// 1. Fetch Package data (limit 5)
	pcgs, err := h.PackageRepo.GetPackageHome()
	// Check for real database errors (excluding ErrRecordNotFound for slices)
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch package data")
		return
	}
	// Note: If no packages are found, pcgs will be an empty slice ([]), and err will be nil.

	// 2. Fetch Bank Accounts data from the database
	bankAccounts, err := h.BankAccountRepo.GetAllBankAccounts()
	// Check for real database errors
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch bank accounts")
		return
	}

	// === FIXES START HERE ===

	// 3. Define pagination and filtering parameters for Contents
	// The ContentRepo.GetContentAll expects `page` (int) and `limit` (int), and returns contents (slice) and total count (int64).
	// Since this is for the homepage, we usually want the first page (1) and a small limit, e.g., 5 or 10.
	const page = 1
	const limit = 10 // Using your defined limit of 10

	// Set up basic filters for the homepage, e.g., sort by latest (Date Desc)
	filters := model.ContentFilters{
		// DateStart and DateEnd are meant to be string types (e.g., "2024-01-01"). Use "" for null/empty.
		DateStart: "",
		DateEnd:   "",

		// SearchTerm is a string type. Use "" for null/empty.
		SearchTerm: "",

		// SortBy should match the string keys used in the repository (e.g., "date_desc")
		SortBy: "date_desc",
	}

	// 4. Fetch Contents data from the database
	// The ContentRepo.GetContentAll function has the signature:
	// GetContentAll(page, limit int, filters model.ContentFilters) ([]model.Content, int64, error)
	// We need to capture the totalCount, even if we don't use it for the homepage response.
	contents, _, err := h.ContentRepo.GetContentAll(page, limit, filters)
	// Check for real database errors
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch contents")
		return
	}
	// Note: If no contents are found, contents will be an empty slice ([]), and err will be nil.
	// The previous comment about bankAccounts was misplaced here.

	// === FIXES END HERE ===

	// 5. Construct the nested response body using fetched data
	currentTime := time.Now().UTC()

	homeData := model.HomeData{
		PackageData: model.DataWrapper{
			Date:  currentTime,
			Count: len(pcgs),
			Items: pcgs,
		},
		// Assign the fetched bank accounts slice
		BankAccounts: bankAccounts,
		Contents:     contents,
	}

	// 6. Send the final JSON response
	writeJSONResponse(w, http.StatusOK, homeData, "success")
}

// ----------------------------------------------------------------------

// --- 2. GET /pcg/all?page=X: Pagination Response ---

func (h *ContentHandler) GetPackageAllPaginated(w http.ResponseWriter, r *http.Request) {
	const limit = 10 // Items per page

	query := r.URL.Query()

	// 1. Pagination extraction
	// Default to page 1
	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	// 2. Filter Extraction
	filters := model.PackageFilters{
		// 1. Date Spans
		DateStart: query.Get("date_start"),
		DateEnd:   query.Get("date_end"),

		// 2. Preference Hotel
		HotelPreference: query.Get("hotel_pref"),

		// 3. Category Filter - 🌟 ADDED HERE 🌟
		Category: query.Get("category"),

		// 4. Include / Search Term
		// Using "include" query param for the general SearchTerm
		SearchTerm: query.Get("include"),

		// 3. Sort
		// Using "sort_by" for sorting functionality
		SortBy: query.Get("sort_by"),
	}

	// 3. Price Range Parsing (Handle potential errors and empty strings)
	if minStr := query.Get("price_min"); minStr != "" {
		if val, err := strconv.ParseFloat(minStr, 64); err == nil {
			filters.PriceMin = val
		} else {
			// Optional: log error or return a bad request error for invalid price format
			log.Printf("Warning: Invalid price_min format: %v", err)
		}
	}
	if maxStr := query.Get("price_max"); maxStr != "" {
		if val, err := strconv.ParseFloat(maxStr, 64); err == nil {
			filters.PriceMax = val
		} else {
			// Optional: log error or return a bad request error for invalid price format
			log.Printf("Warning: Invalid price_max format: %v", err)
		}
	}

	// 4. Call the repository with filters
	pcgs, _, err := h.PackageRepo.GetPackageAll(page, limit, filters)
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch packages")
		return
	}

	// 5. Construct and send the paginated response
	pcgResponse := model.PaginatedPackageResponse{
		Date:  time.Now().UTC(),
		Count: len(pcgs),
		Page:  page,
		Items: pcgs,
	}

	paginatedResponse := model.PaginatedAPIResponse{
		Data:    pcgResponse,
		Code:    http.StatusOK,
		Message: "success",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(paginatedResponse); err != nil {
		http.Error(w, `{"message": "Error encoding response"}`, http.StatusInternalServerError)
	}
}

// --- 3. POST /pcg: Create Package ---

func (h *ContentHandler) CreatePackage(w http.ResponseWriter, r *http.Request) {
	var pcg model.Package
	if err := json.NewDecoder(r.Body).Decode(&pcg); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Let the database or repository assign the ID (e.g., auto-increment) or
	// add a separate UUID field to the model if you require UUIDs.
	// Do not assign uuid.UUID to a uint field.

	if err := h.PackageRepo.CreatePackage(r.Context(), &pcg); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create pcg")
		return
	}

	writeJSONResponse(w, http.StatusCreated, pcg, "Package successfully created")
}

// --- 3B. POST /pcg/upload-image: Upload Package Image ---

func (h *ContentHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Limit request size (e.g., 10MB)
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10MB

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Missing file field")
		return
	}
	defer file.Close()

	// Ensure upload dir exists
	uploadDir := "/app/public/uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create upload directory")
		return
	}

	// Build filename: uuid + original ext (sanitized)
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".bin"
	}
	filename := uuid.New().String() + "-" + strconv.FormatInt(time.Now().Unix(), 10) + ext
	outPath := filepath.Join(uploadDir, filename)

	out, err := os.Create(outPath)
	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to save file")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to write file")
		return
	}

	// Return relative URL to file. Frontend will attempt to resolve relative -> absolute.
	urlPath := "/uploads/" + filename
	resp := map[string]string{"url": urlPath}
	writeJSONResponse(w, http.StatusCreated, resp, "upload successful")
}

// --- 3C. POST /content/upload-video: Upload Video ---

func (h *ContentHandler) UploadVideo(w http.ResponseWriter, r *http.Request) {
	// 1. INCREASE LIMIT: Videos are much larger (e.g., 100MB max)
	const maxVideoSize = 100 << 20 // 100MB (Adjust this size as needed)
	r.Body = http.MaxBytesReader(w, r.Body, maxVideoSize)

	if err := r.ParseMultipartForm(maxVideoSize); err != nil {
		// Use a clearer error message for size violations
		if err.Error() == "http: request body too large" {
			writeJSONResponse(w, http.StatusRequestEntityTooLarge, nil, fmt.Sprintf("File is too large. Max size is %dMB", maxVideoSize/(1<<20)))
			return
		}
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Missing file field")
		return
	}
	defer file.Close()

	// 2. DEDICATED DIRECTORY: Use a separate directory for videos
	videoDir := "/app/public/videos"
	if err := os.MkdirAll(videoDir, 0755); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create video upload directory")
		return
	}

	// Build filename: uuid + original ext
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".mp4" // Default to a common video extension if none is found
	}
	// Ensure the extension is safe/whitelisted if necessary, e.g., .mp4, .mov, .webm
	filename := uuid.New().String() + "-" + strconv.FormatInt(time.Now().Unix(), 10) + ext
	outPath := filepath.Join(videoDir, filename)

	// 3. Save the file
	out, err := os.Create(outPath)
	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to save video file")
		return
	}
	defer out.Close()

	if _, err := io.Copy(out, file); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to write video file")
		return
	}

	// 4. Return relative URL (Note the change in path: /videos/)
	urlPath := "/videos/" + filename
	resp := map[string]string{"url": urlPath}
	writeJSONResponse(w, http.StatusCreated, resp, "video upload successful")
}

// --- 4. GET /pcg/detail/{id}: Get Package Detail ---

func (h *ContentHandler) GetPackageDetail(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	pcg, err := h.PackageRepo.GetPackageByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			writeJSONResponse(w, http.StatusNotFound, nil, "Package not found")
			return
		}
		// It's good practice to log internal errors before returning 500
		log.Printf("Failed to retrieve package ID %s: %v", id, err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve package data")
		return
	}

	writeJSONResponse(w, http.StatusOK, pcg, "success")
}

// --- 5. PUT /pcg/detail/{id}: Update Package ---

func (h *ContentHandler) UpdatePackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid package ID format. Must be a valid integer.")
		return
	}

	var updatedPackage model.Package
	if err := json.NewDecoder(r.Body).Decode(&updatedPackage); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	updatedPackage.ID = uint(id)

	if err := h.PackageRepo.UpdatePackage(&updatedPackage); err != nil {
		if err == gorm.ErrRecordNotFound {
			writeJSONResponse(w, http.StatusNotFound, nil, "Package not found for update")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update pcg")
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedPackage, "Package successfully updated")
}

// --- 6. DELETE /pcg/detail/{id}: Delete Package ---

func (h *ContentHandler) DeletePackage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// FIX: Change UUID validation to integer (uint) validation
	// because Package model uses gorm.Model (integer ID).
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid package ID format. Must be a valid integer.")
		return
	}

	if err := h.PackageRepo.DeletePackage(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			writeJSONResponse(w, http.StatusNotFound, nil, "Package not found for deletion")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete pcg")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Package successfully deleted")
}

func (h *ContentHandler) CreateBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	var bankAccount model.BankAccount
	if err := json.NewDecoder(r.Body).Decode(&bankAccount); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// 💡 Important: Assign a new UUID for the bank account ID.
	bankAccount.ID = uuid.New()

	// 💡 Optional: Add validation logic here (e.g., check if BankName, Number, and PackageID are present)

	if err := h.BankAccountRepo.CreateBankAccount(&bankAccount); err != nil {
		// Check for potential foreign key constraint violation (PackageID not found)
		// GORM may return a specific error depending on the DB driver.
		// For simplicity, handle all repo errors as Internal Server Error here.
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create bank account")
		return
	}

	writeJSONResponse(w, http.StatusCreated, bankAccount, "Bank account successfully created")
}

// ----------------------------------------------------------------------

func (h *ContentHandler) GetAllBankAccountsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Fetch all bank accounts from the repository
	bankAccounts, err := h.BankAccountRepo.GetAllBankAccounts()

	// 2. Handle potential database errors (excluding gorm.ErrRecordNotFound,
	// as fetching a slice returns an empty slice and nil error when no records exist).
	if err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve bank accounts")
		return
	}

	// 3. Respond with the list
	// If successful, bankAccounts will be a slice (potentially empty), and the status is 200 OK.
	writeJSONResponse(w, http.StatusOK, bankAccounts, "Successfully retrieved all bank accounts")
}

// --- 8. GET /bank-account/{id}: Get Bank Account Detail ---

func (h *ContentHandler) GetBankAccountDetailHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	// We need a GetByID method in the repository for this. (Assuming it exists or will be added)
	// If not, we'll use a direct GORM query within the repo layer.
	// For this example, let's assume you've added: GetBankAccountByID(id uuid.UUID) (model.BankAccount, error)
	bankAccount, err := h.BankAccountRepo.GetBankAccountByID(id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Bank account not found")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve bank account")
		return
	}

	writeJSONResponse(w, http.StatusOK, bankAccount, "success")
}

// --- 9. PUT /bank-account/{id}: Update Bank Account ---

func (h *ContentHandler) UpdateBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	var updatedAccount model.BankAccount
	if err := json.NewDecoder(r.Body).Decode(&updatedAccount); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Ensure the ID from the URL is the one used for the update (prevents ID spoofing in the body)
	updatedAccount.ID = id

	if err := h.BankAccountRepo.UpdateBankAccount(id, &updatedAccount); err != nil {
		// Assume repository returns a specific error if record is not found (e.g., "bank account not found")
		// NOTE: If your repo only returns gorm.ErrRecordNotFound, use errors.Is(err, gorm.ErrRecordNotFound)
		if err.Error() == "bank account not found" {
			writeJSONResponse(w, http.StatusNotFound, nil, "Bank account not found for update")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update bank account")
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedAccount, "Bank account successfully updated")
}

// ----------------------------------------------------------------------

// --- 10. DELETE /bank-account/{id}: Delete Bank Account ---

func (h *ContentHandler) DeleteBankAccountHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid bank account ID format. Must be a valid UUID.")
		return
	}

	if err := h.BankAccountRepo.DeleteBankAccount(id); err != nil {
		// Assume repository returns a specific error if record is not found
		if err.Error() == "bank account not found" {
			writeJSONResponse(w, http.StatusNotFound, nil, "Bank account not found for deletion")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete bank account")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Bank account successfully deleted")
}

// --- 11. GET /content/all?page=X: Content Pagination Response ---
func (h *ContentHandler) GetContentAllPaginated(w http.ResponseWriter, r *http.Request) {
	const limit = 10
	query := r.URL.Query()

	// 1. Pagination extraction
	page, err := strconv.Atoi(query.Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	// 2. Filter Extraction (FIX: Added Type extraction based on previous conversation)
	filters := model.ContentFilters{
		DateStart:  query.Get("date_start"),
		DateEnd:    query.Get("date_end"),
		SearchTerm: query.Get("include"),
		SortBy:     query.Get("sort_by"),
		Type:       query.Get("type"), // Added Type filter extraction
	}

	// 3. Call the repository with filters (FIX: Capture totalCount)
	cnts, totalCount, err := h.ContentRepo.GetContentAll(page, limit, filters)
	if err != nil && err != gorm.ErrRecordNotFound {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to fetch content")
		return
	}

	// 4. Construct and send the paginated response (FIX: Use TotalCount)
	cntResponse := model.PaginatedContentResponse{
		Date:       time.Now().UTC(),
		Count:      len(cnts),
		Page:       page,
		TotalCount: totalCount, // Assuming you added this to PaginatedContentResponse
		Items:      cnts,
	}

	// FIX: Use the helper function for consistency
	writeJSONResponse(w, http.StatusOK, cntResponse, "success")
}

// --- 12. POST /content: Create Content ---

func (h *ContentHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
	var cnt model.Content

	// 1. Decode the request body into the model.Content struct
	if err := json.NewDecoder(r.Body).Decode(&cnt); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Capture the IDs BEFORE calling the repo, as the repo function
	// does not change them, but we need them for the successful response.
	packageIDs := cnt.PackageIDs
	userIDs := cnt.UserIDs

	// 2. Call the repository to create the content record
	if err := h.ContentRepo.CreateContent(r.Context(), &cnt); err != nil {

		// --- Enhanced Error Handling ---

		// A. Handle potential database constraint errors (e.g., duplicate unique key)
		if strings.Contains(err.Error(), "violates unique constraint") {
			writeJSONResponse(w, http.StatusConflict, nil, "Content already exists with the provided unique field value.")
			return
		}

		// B. Handle the specific association validation errors (Bad IDs)
		// that we added in the repository function (Step 2 & 3).
		if strings.Contains(err.Error(), "could not find all specified") {
			writeJSONResponse(w, http.StatusBadRequest, nil, "One or more Package or User IDs provided are invalid.")
			return
		}

		// C. Default: Generic Internal Server Error
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create content due to an internal error.")
		return
	}

	// --- 3. Prepare and Send a Success Response ---

	// Put the IDs back into the struct for the JSON output.
	// This is necessary because the `Packages` and `Users` slices are json:"-",
	// but the ID slices (PackageIDs, UserIDs) are json:"packageIds" and json:"userIds" (and gorm:"-").
	cnt.PackageIDs = packageIDs
	cnt.UserIDs = userIDs

	writeJSONResponse(w, http.StatusCreated, cnt, "Content successfully created")
}

// --- 13. GET /content/{id}: Get Detail Content ---

func (h *ContentHandler) GetContentDetail(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the 'id' from the URL variables
	vars := mux.Vars(r)
	id := vars["id"]

	// 2. Fetch the content data using the repository
	content, err := h.ContentRepo.GetContentByID(id)
	if err != nil {
		// 3. Handle Record Not Found error (404)
		if err == gorm.ErrRecordNotFound {
			writeJSONResponse(w, http.StatusNotFound, nil, "Content not found")
			return
		}

		// 4. Handle other internal errors (500)
		log.Printf("Failed to retrieve content ID %s: %v", id, err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to retrieve content data")
		return
	}

	// 5. Write the successful JSON response (200 OK)
	writeJSONResponse(w, http.StatusOK, content, "success")
}

// --- 14. PUT /content/{id}: Update Content ---

func (h *ContentHandler) UpdateContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]

	// 1. Parse the ID from the URL path, assuming it is a standard integer ID (uint)
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid content ID format. Must be a valid integer.")
		return
	}

	// 2. Decode the incoming JSON payload
	var updatedContent model.Content
	if err := json.NewDecoder(r.Body).Decode(&updatedContent); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// 3. Crucial: Assign the validated ID from the URL to the struct
	updatedContent.ID = uint(id)

	// 4. Call the repository update method
	if err := h.ContentRepo.UpdateContent(&updatedContent); err != nil {
		if err == gorm.ErrRecordNotFound {
			writeJSONResponse(w, http.StatusNotFound, nil, "Content not found for update")
			return
		}
		// Log the internal error for debugging purposes
		log.Printf("Failed to update content ID %s: %v", idStr, err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update content")
		return
	}

	// 5. Respond with success
	writeJSONResponse(w, http.StatusOK, updatedContent, "Content successfully updated")
}

// --- 15. DELETE /content/{id}: Delete Content ---

func (h *ContentHandler) DeleteContent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// 1. Validate the ID format (assuming model.Content uses gorm.Model with integer ID)
	if _, err := strconv.ParseUint(id, 10, 64); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid content ID format. Must be a valid integer.")
		return
	}

	// 2. Call the repository to perform the deletion
	if err := h.ContentRepo.DeleteContent(id); err != nil {
		if err == gorm.ErrRecordNotFound {
			// This check assumes your ContentRepo.DeleteContent returns gorm.ErrRecordNotFound
			// if the record was not found (i.e., RowsAffected == 0).
			writeJSONResponse(w, http.StatusNotFound, nil, "Content not found for deletion")
			return
		}

		// Log the internal error before returning 500
		log.Printf("Failed to delete content ID %s: %v", id, err)
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete content")
		return
	}

	// 3. Respond with success (200 OK, no data)
	writeJSONResponse(w, http.StatusOK, nil, "Content successfully deleted")
}

// ----------------------------------------------------------------------
// --- NEW CONTENT LIKE HANDLERS ---
// ----------------------------------------------------------------------

// POST /content/{id}/like: Creates a new like for a content item
func (h *ContentHandler) CreateLikeHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["id"]

	// Get UserID from context (assuming AuthMiddleware sets this)
	userID := r.Context().Value("userID")
	if userID == nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "User not authenticated")
		return
	}

	// Parse content ID (Assuming Content uses uint ID from gorm.Model)
	contentID, err := strconv.ParseUint(contentIDStr, 10, 32)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid content ID format")
		return
	}

	// Create the Like model
	like := model.Like{
		UserID:    userID.(string), // Cast to string
		ContentID: uint(contentID),
	}

	// Call the repository to create the like
	if err := h.ContentRepo.CreateLike(r.Context(), &like); err != nil {
		// Handle unique constraint violation (user already liked) or other errors
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create like. May already exist.")
		return
	}

	writeJSONResponse(w, http.StatusCreated, like, "Content successfully liked")
}

// DELETE /content/{contentId}/like: Deletes a like from a content item
func (h *ContentHandler) DeleteLikeHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["contentId"]

	// Get UserID from context (assuming AuthMiddleware sets this)
	userID := r.Context().Value("userID")
	if userID == nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "User not authenticated")
		return
	}

	// Optional: Validate content ID format (assuming contentId is not needed for DB delete, but good for validation)
	if _, err := strconv.ParseUint(contentIDStr, 10, 32); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid content ID format")
		return
	}

	// Call the repository to delete the like
	if err := h.ContentRepo.DeleteLike(contentIDStr, userID.(string)); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Like not found")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete like")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Like successfully deleted")
}

// ----------------------------------------------------------------------
// --- NEW CONTENT COMMENT HANDLERS ---
// ----------------------------------------------------------------------

// POST /content/{id}/comment: Creates a new comment for a content item
func (h *ContentHandler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	contentIDStr := vars["id"]

	userID := r.Context().Value("userID")
	if userID == nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "User not authenticated")
		return
	}

	contentID, err := strconv.ParseUint(contentIDStr, 10, 32)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid content ID format")
		return
	}

	var comment model.Comment
	if err := json.NewDecoder(r.Body).Decode(&comment); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Set Comment data from URL and Context
	comment.ID = uuid.New()
	comment.UserID = userID.(string)
	comment.ContentID = uint(contentID)

	if err := h.ContentRepo.CreateComment(r.Context(), &comment); err != nil {
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to create comment")
		return
	}

	writeJSONResponse(w, http.StatusCreated, comment, "Comment successfully created")
}

// PUT /content/comment/{id}: Updates an existing comment
func (h *ContentHandler) UpdateCommentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	commentIDStr := vars["id"]

	userID := r.Context().Value("userID")
	if userID == nil {
		writeJSONResponse(w, http.StatusUnauthorized, nil, "User not authenticated")
		return
	}

	commentID, err := uuid.Parse(commentIDStr)
	if err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid comment ID format (must be UUID)")
		return
	}

	var updatedComment model.Comment
	if err := json.NewDecoder(r.Body).Decode(&updatedComment); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid request payload")
		return
	}

	// Enforce the ID from the URL
	updatedComment.ID = commentID

	// NOTE: Authorization check (to ensure the user updating is the original user)
	// is typically done inside the repository layer or service layer after fetching the comment.
	// Assuming the repo/service handles the authorization check.

	if err := h.ContentRepo.UpdateComment(&updatedComment); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Comment not found")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to update comment")
		return
	}

	writeJSONResponse(w, http.StatusOK, updatedComment, "Comment successfully updated")
}

// DELETE /content/comment/{id}: Deletes a comment by ID
func (h *ContentHandler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	commentIDStr := vars["id"]

	// NOTE: Authorization check (to ensure the user deleting is the original user or an Admin)
	// is crucial and should be implemented in AuthMiddleware or the repository logic.

	if _, err := uuid.Parse(commentIDStr); err != nil {
		writeJSONResponse(w, http.StatusBadRequest, nil, "Invalid comment ID format (must be UUID)")
		return
	}

	if err := h.ContentRepo.DeleteComment(commentIDStr); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			writeJSONResponse(w, http.StatusNotFound, nil, "Comment not found for deletion")
			return
		}
		writeJSONResponse(w, http.StatusInternalServerError, nil, "Failed to delete comment")
		return
	}

	writeJSONResponse(w, http.StatusOK, nil, "Comment successfully deleted")
}
