package handlers

import (
	"antique_repute/middleware"
	"antique_repute/models"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type BidHandler struct {
	db *gorm.DB
}

func NewBidHandler(db *gorm.DB) *BidHandler {
	return &BidHandler{
		db: db,
	}
}

// CreateBid creates a new bid on a project
func (h *BidHandler) CreateBid(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	var req models.BidCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Check if project exists and is still accepting bids
	var project models.Project
	if err := h.db.First(&project, req.ProjectID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Project not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch project", http.StatusInternalServerError)
		return
	}

	// Check if project is still accepting bids
	if project.BidStatus != "progress" {
		http.Error(w, "Project is no longer accepting bids", http.StatusBadRequest)
		return
	}

	// Check if end date has passed
	if project.EndDate.Before(time.Now()) {
		http.Error(w, "Bidding period has ended", http.StatusBadRequest)
		return
	}

	// Check if user is not the project creator
	if project.CreatedBy == user.UserID {
		http.Error(w, "You cannot bid on your own project", http.StatusBadRequest)
		return
	}

	// Check if bid amount is higher than base price
	if req.BidAmount <= project.BasePrice {
		http.Error(w, "Bid amount must be higher than base price", http.StatusBadRequest)
		return
	}

	// Check if user has already bid on this project
	var existingBid models.Bid
	if err := h.db.Where("project_id = ? AND user_id = ?", req.ProjectID, user.UserID).First(&existingBid).Error; err == nil {
		http.Error(w, "You have already bid on this project", http.StatusConflict)
		return
	}

	// Create new bid
	bid := models.Bid{
		ProjectID: req.ProjectID,
		UserID:    user.UserID,
		BidAmount: req.BidAmount,
		BidStatus: "progress",
	}

	// Save bid to database
	if err := h.db.Create(&bid).Error; err != nil {
		http.Error(w, "Failed to create bid", http.StatusInternalServerError)
		return
	}

	// Load related data
	h.db.Preload("Project").Preload("Project.Creator").Preload("User").First(&bid, bid.BidID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.bidToResponse(&bid))
}

// GetBids returns a list of bids with pagination
func (h *BidHandler) GetBids(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	projectID := r.URL.Query().Get("project_id")
	userID := r.URL.Query().Get("user_id")
	status := r.URL.Query().Get("status")

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Build query
	query := h.db.Model(&models.Bid{}).Preload("User")

	// Apply filters
	if projectID != "" {
		query = query.Where("project_id = ?", projectID)
	}
	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	if status != "" {
		query = query.Where("bid_status = ?", status)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get bids
	var bids []models.Bid
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&bids).Error; err != nil {
		http.Error(w, "Failed to fetch bids", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var bidResponses []models.BidResponse
	for _, bid := range bids {
		bidResponses = append(bidResponses, h.bidToResponse(&bid))
	}

	response := models.BidListResponse{
		Bids:  bidResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetBid returns a specific bid by ID
func (h *BidHandler) GetBid(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bidID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid bid ID", http.StatusBadRequest)
		return
	}

	var bid models.Bid
	if err := h.db.Preload("User").First(&bid, bidID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Bid not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch bid", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.bidToResponse(&bid))
}

// GetUserBids returns bids made by the current user
func (h *BidHandler) GetUserBids(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	status := r.URL.Query().Get("status")

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Build query
	query := h.db.Model(&models.Bid{}).Where("user_id = ?", user.UserID).Preload("User")

	// Filter by status if provided
	if status != "" {
		query = query.Where("bid_status = ?", status)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get bids
	var bids []models.Bid
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&bids).Error; err != nil {
		http.Error(w, "Failed to fetch bids", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var bidResponses []models.BidResponse
	for _, bid := range bids {
		bidResponses = append(bidResponses, h.bidToResponse(&bid))
	}

	response := models.BidListResponse{
		Bids:  bidResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetProjectBids returns all bids for a specific project
func (h *BidHandler) GetProjectBids(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	projectID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	// Check if project exists
	var project models.Project
	if err := h.db.First(&project, projectID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Project not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch project", http.StatusInternalServerError)
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Get total count
	var total int64
	h.db.Model(&models.Bid{}).Where("project_id = ?", projectID).Count(&total)

	// Get bids
	var bids []models.Bid
	if err := h.db.Where("project_id = ?", projectID).Preload("User").Offset(offset).Limit(limit).Order("bid_amount DESC").Find(&bids).Error; err != nil {
		http.Error(w, "Failed to fetch bids", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var bidResponses []models.BidResponse
	for _, bid := range bids {
		bidResponses = append(bidResponses, h.bidToResponse(&bid))
	}

	response := models.BidListResponse{
		Bids:  bidResponses,
		Total: total,
		Page:  page,
		Limit: limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// bidToResponse converts a Bid model to BidResponse
func (h *BidHandler) bidToResponse(bid *models.Bid) models.BidResponse {
	return models.BidResponse{
		BidID:     bid.BidID,
		ProjectID: bid.ProjectID,
		UserID:    bid.UserID,
		BidAmount: bid.BidAmount,
		BidStatus: bid.BidStatus,
		CreatedAt: bid.CreatedAt,
		User: models.UserResponse{
			UserID:    bid.User.UserID,
			FullName:  bid.User.FullName,
			Email:     bid.User.Email,
			PhoneNo:   bid.User.PhoneNo,
			CreatedAt: bid.User.CreatedAt,
		},
	}
}

// RegisterRoutes registers bid-related routes
func (h *BidHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/bids", h.CreateBid).Methods("POST")
	router.HandleFunc("/bids", h.GetBids).Methods("GET")
	router.HandleFunc("/bids/{id}", h.GetBid).Methods("GET")
	router.HandleFunc("/user/bids", h.GetUserBids).Methods("GET")
	router.HandleFunc("/projects/{id}/bids", h.GetProjectBids).Methods("GET")
}
