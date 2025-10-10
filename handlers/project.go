package handlers

import (
	"antique_repute/middleware"
	"antique_repute/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type ProjectHandler struct {
	db *gorm.DB
}

func NewProjectHandler(db *gorm.DB) *ProjectHandler {
	return &ProjectHandler{
		db: db,
	}
}

// CreateProject creates a new project
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	var req models.ProjectCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate end date is in the future
	if req.EndDate.Before(time.Now()) {
		http.Error(w, "End date must be in the future", http.StatusBadRequest)
		return
	}

	// Check if project with same title already exists
	var existingProject models.Project
	if err := h.db.Where("title = ?", req.Title).First(&existingProject).Error; err == nil {
		http.Error(w, "A project with this title already exists", http.StatusConflict)
		return
	}

	// Create new project - automatically assign project type based on user type
	project := models.Project{
		Title:       req.Title,
		Description: req.Description,
		BasePrice:   req.BasePrice,
		ProjectType: user.UserType, // Automatically assign based on user type
		BidStatus:   "progress",
		CreatedBy:   user.UserID,
		EndDate:     req.EndDate,
	}

	// Save project to database
	if err := h.db.Create(&project).Error; err != nil {
		// Check if it's a unique constraint violation
		if strings.Contains(err.Error(), "unique_project_title") || strings.Contains(err.Error(), "duplicate key") {
			http.Error(w, "A project with this title already exists", http.StatusConflict)
			return
		}
		http.Error(w, "Failed to create project: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Create project images if provided
	var projectImages []models.ProjectImage
	for i, imgReq := range req.Images {
		projectImage := models.ProjectImage{
			ProjectID:    project.ProjectID,
			ImageURL:     imgReq.ImageURL,
			ImageAltText: imgReq.ImageAltText,
			DisplayOrder: imgReq.DisplayOrder,
		}
		// If no display order specified, use the index
		if projectImage.DisplayOrder == 0 {
			projectImage.DisplayOrder = i + 1
		}
		projectImages = append(projectImages, projectImage)
	}

	// Save project images
	if len(projectImages) > 0 {
		if err := h.db.Create(&projectImages).Error; err != nil {
			http.Error(w, "Failed to create project images: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Convert project images to response format
	var imageResponses []models.ProjectImageResponse
	for _, img := range projectImages {
		imageResponses = append(imageResponses, models.ProjectImageResponse{
			ImageID:      img.ImageID,
			ProjectID:    img.ProjectID,
			ImageURL:     img.ImageURL,
			ImageAltText: img.ImageAltText,
			DisplayOrder: img.DisplayOrder,
			CreatedAt:    img.CreatedAt,
		})
	}

	// Create a simple response without loading relationships
	response := models.ProjectResponse{
		ProjectID:   project.ProjectID,
		Title:       project.Title,
		Description: project.Description,
		Images:      imageResponses,
		BasePrice:   project.BasePrice,
		ProjectType: project.ProjectType,
		BidStatus:   project.BidStatus,
		CreatedBy:   project.CreatedBy,
		Creator: models.UserResponse{
			UserID:    user.UserID,
			FullName:  user.FullName,
			Email:     user.Email,
			PhoneNo:   user.PhoneNo,
			UserType:  user.UserType,
			CreatedAt: user.CreatedAt,
		},
		EndDate:   project.EndDate,
		CreatedAt: project.CreatedAt,
		BidCount:  0,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetProjects returns a list of projects with pagination
func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	user, ok := r.Context().Value("user").(*models.User)
	if !ok {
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
	query := h.db.Model(&models.Project{}).Preload("Creator")

	// Filter by user type: VIP users can see all projects, NORMAL users can only see NORMAL projects
	if user.UserType == "NORMAL" {
		query = query.Where("project_type = ?", "NORMAL")
	}

	// Filter by status if provided
	if status != "" {
		query = query.Where("bid_status = ?", status)
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get projects with images
	var projects []models.Project
	if err := query.Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order("display_order ASC")
	}).Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		http.Error(w, "Failed to fetch projects", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var projectResponses []models.ProjectResponse
	for _, project := range projects {
		// Get bid count for each project
		var bidCount int64
		h.db.Model(&models.Bid{}).Where("project_id = ?", project.ProjectID).Count(&bidCount)

		response := h.projectToResponse(&project)
		response.BidCount = int(bidCount)
		projectResponses = append(projectResponses, response)
	}

	response := models.ProjectListResponse{
		Projects: projectResponses,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetProject returns a specific project by ID
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	// Get user from context (set by auth middleware)
	user, ok := r.Context().Value("user").(*models.User)
	if !ok {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
		return
	}

	vars := mux.Vars(r)
	projectID, err := strconv.ParseUint(vars["id"], 10, 32)
	if err != nil {
		http.Error(w, "Invalid project ID", http.StatusBadRequest)
		return
	}

	var project models.Project
	if err := h.db.Preload("Creator").Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order("display_order ASC")
	}).Preload("Bids").Preload("Bids.User").First(&project, projectID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			http.Error(w, "Project not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to fetch project", http.StatusInternalServerError)
		return
	}

	// Check if user can access this project
	if project.ProjectType == "VIP" && user.UserType == "NORMAL" {
		http.Error(w, "Access denied: VIP projects are only accessible to VIP users", http.StatusForbidden)
		return
	}

	// Get bid count
	var bidCount int64
	h.db.Model(&models.Bid{}).Where("project_id = ?", project.ProjectID).Count(&bidCount)

	response := h.projectToResponse(&project)
	response.BidCount = int(bidCount)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetUserProjects returns projects created by the current user
func (h *ProjectHandler) GetUserProjects(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r)
	if user == nil {
		http.Error(w, "User not found in context", http.StatusUnauthorized)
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
	h.db.Model(&models.Project{}).Where("created_by = ?", user.UserID).Count(&total)

	// Get projects with images
	var projects []models.Project
	if err := h.db.Where("created_by = ?", user.UserID).Preload("Creator").Preload("Images", func(db *gorm.DB) *gorm.DB {
		return db.Order("display_order ASC")
	}).Offset(offset).Limit(limit).Order("created_at DESC").Find(&projects).Error; err != nil {
		http.Error(w, "Failed to fetch projects", http.StatusInternalServerError)
		return
	}

	// Convert to response format
	var projectResponses []models.ProjectResponse
	for _, project := range projects {
		// Get bid count for each project
		var bidCount int64
		h.db.Model(&models.Bid{}).Where("project_id = ?", project.ProjectID).Count(&bidCount)

		response := h.projectToResponse(&project)
		response.BidCount = int(bidCount)
		projectResponses = append(projectResponses, response)
	}

	response := models.ProjectListResponse{
		Projects: projectResponses,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// projectToResponse converts a Project model to ProjectResponse
func (h *ProjectHandler) projectToResponse(project *models.Project) models.ProjectResponse {
	// Convert project images to response format
	var imageResponses []models.ProjectImageResponse
	for _, img := range project.Images {
		imageResponses = append(imageResponses, models.ProjectImageResponse{
			ImageID:      img.ImageID,
			ProjectID:    img.ProjectID,
			ImageURL:     img.ImageURL,
			ImageAltText: img.ImageAltText,
			DisplayOrder: img.DisplayOrder,
			CreatedAt:    img.CreatedAt,
		})
	}

	return models.ProjectResponse{
		ProjectID:   project.ProjectID,
		Title:       project.Title,
		Description: project.Description,
		Images:      imageResponses,
		BasePrice:   project.BasePrice,
		ProjectType: project.ProjectType,
		BidStatus:   project.BidStatus,
		CreatedBy:   project.CreatedBy,
		Creator: models.UserResponse{
			UserID:    project.Creator.UserID,
			FullName:  project.Creator.FullName,
			Email:     project.Creator.Email,
			PhoneNo:   project.Creator.PhoneNo,
			UserType:  project.Creator.UserType,
			CreatedAt: project.Creator.CreatedAt,
		},
		EndDate:   project.EndDate,
		CreatedAt: project.CreatedAt,
	}
}

// RegisterRoutes registers project-related routes
func (h *ProjectHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/projects", h.CreateProject).Methods("POST")
	router.HandleFunc("/projects", h.GetProjects).Methods("GET")
	router.HandleFunc("/projects/{id}", h.GetProject).Methods("GET")
	router.HandleFunc("/user/projects", h.GetUserProjects).Methods("GET")
}
