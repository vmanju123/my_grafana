package api

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/grafana/grafana/pkg/api/routing"
	"github.com/grafana/grafana/pkg/middleware"
	"github.com/grafana/grafana/pkg/models"
	"github.com/grafana/grafana/pkg/services/canvasstorage"
	"github.com/grafana/grafana/pkg/util"
)

// CanvasStorageRequest represents the request structure for canvas storage operations
type CanvasStorageRequest struct {
	DashboardUID string                 `json:"dashboardUid" binding:"Required"`
	PanelID      string                 `json:"panelId" binding:"Required"`
	Layer        int                    `json:"layer" binding:"Required"`
	Data         map[string]interface{} `json:"data"`
}

// RegisterCanvasStorageRoutes registers all canvas storage related routes
func (hs *HTTPServer) registerCanvasStorageRoutes() {
	reqSignedIn := middleware.ReqSignedIn

	// Canvas storage API routes
	hs.RouteRegister.Group("/api/canvas", func(canvasRoute routing.RouteRegister) {
		// Save canvas state - handle manually to avoid binding validation issues
		canvasRoute.Post("/save", reqSignedIn, Wrap(hs.SaveCanvasStateManual))

		// Load canvas state
		canvasRoute.Get("/load", reqSignedIn, Wrap(hs.LoadCanvasState))

		// Clear canvas state
		canvasRoute.Delete("/clear", reqSignedIn, Wrap(hs.ClearCanvasState))

		// Health check
		canvasRoute.Get("/health", Wrap(hs.CanvasStorageHealth))

		// Debug endpoint to list stored dashboards
		canvasRoute.Get("/list", reqSignedIn, Wrap(hs.ListStoredDashboards))
	})
}

// SaveCanvasState saves canvas state data
func (hs *HTTPServer) SaveCanvasState(c *models.ReqContext, req CanvasStorageRequest) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	// Log the request for debugging
	hs.log.Info("Saving canvas state",
		"dashboardUid", req.DashboardUID,
		"panelId", req.PanelID,
		"layer", req.Layer,
		"dataKeys", len(req.Data))

	storageReq := &canvasstorage.StorageRequest{
		DashboardUID: req.DashboardUID,
		PanelID:      req.PanelID,
		Layer:        req.Layer,
		Data:         req.Data,
	}

	if err := canvasService.Save(storageReq); err != nil {
		hs.log.Error("Failed to save canvas state", "error", err)
		return Error(500, "Failed to save canvas state", err)
	}

	return JSON(200, util.DynMap{
		"success": true,
		"message": "Data saved successfully",
	})
}

// SaveCanvasStateManual manually handles the save request to avoid binding validation issues
func (hs *HTTPServer) SaveCanvasStateManual(c *models.ReqContext) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	// Parse the request body manually
	var req CanvasStorageRequest
	body, err := c.Req.Body().Bytes()
	if err != nil {
		hs.log.Error("Failed to read request body", "error", err)
		return Error(400, "Failed to read request body", err)
	}

	if err := json.Unmarshal(body, &req); err != nil {
		hs.log.Error("Failed to parse request body", "error", err)
		return Error(400, "Invalid request body", err)
	}

	// Validate required fields
	if req.DashboardUID == "" {
		return Error(400, "dashboardUid is required", nil)
	}
	if req.PanelID == "" {
		return Error(400, "panelId is required", nil)
	}
	if req.Layer < 0 {
		return Error(400, "layer must be a non-negative integer", nil)
	}

	// Log the request for debugging
	hs.log.Info("Saving canvas state manually",
		"dashboardUid", req.DashboardUID,
		"panelId", req.PanelID,
		"layer", req.Layer,
		"dataKeys", len(req.Data))

	storageReq := &canvasstorage.StorageRequest{
		DashboardUID: req.DashboardUID,
		PanelID:      req.PanelID,
		Layer:        req.Layer,
		Data:         req.Data,
	}

	if err := canvasService.Save(storageReq); err != nil {
		hs.log.Error("Failed to save canvas state", "error", err)
		return Error(500, "Failed to save canvas state", err)
	}

	return JSON(200, util.DynMap{
		"success": true,
		"message": "Data saved successfully",
	})
}

// LoadCanvasState loads canvas state data
func (hs *HTTPServer) LoadCanvasState(c *models.ReqContext) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	dashboardUID := c.Query("dashboardUid")
	panelID := c.Query("panelId")
	layerStr := c.Query("layer")

	if dashboardUID == "" || panelID == "" || layerStr == "" {
		return Error(400, "Missing dashboardUid, panelId or layer parameter", nil)
	}

	layer, err := strconv.Atoi(layerStr)
	if err != nil {
		return Error(400, "Invalid layer parameter", err)
	}

	canvasState, err := canvasService.Load(dashboardUID, panelID, layer)
	if err != nil {
		hs.log.Error("Failed to load canvas state", "error", err)
		return Error(500, "Failed to load canvas state", err)
	}

	if canvasState == nil {
		return JSON(200, util.DynMap{
			"success": true,
			"message": "No data found",
			"data":    nil,
		})
	}

	return JSON(200, util.DynMap{
		"success": true,
		"message": "Data loaded successfully",
		"data":    canvasState,
	})
}

// ClearCanvasState clears canvas state data
func (hs *HTTPServer) ClearCanvasState(c *models.ReqContext) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	dashboardUID := c.Query("dashboardUid")
	panelID := c.Query("panelId")
	layerStr := c.Query("layer")

	if dashboardUID == "" || panelID == "" || layerStr == "" {
		return Error(400, "Missing dashboardUid, panelId or layer parameter", nil)
	}

	layer, err := strconv.Atoi(layerStr)
	if err != nil {
		return Error(400, "Invalid layer parameter", err)
	}

	if err := canvasService.Clear(dashboardUID, panelID, layer); err != nil {
		hs.log.Error("Failed to clear canvas state", "error", err)
		return Error(500, "Failed to clear canvas state", err)
	}

	return JSON(200, util.DynMap{
		"success": true,
		"message": "Data cleared successfully",
	})
}

// CanvasStorageHealth checks the health of the canvas storage service
func (hs *HTTPServer) CanvasStorageHealth(c *models.ReqContext) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	if err := canvasService.Health(); err != nil {
		hs.log.Error("Canvas storage service health check failed", "error", err)
		return Error(500, "Canvas storage service unhealthy", err)
	}

	return JSON(200, util.DynMap{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// ListStoredDashboards lists all stored dashboard UIDs for debugging
func (hs *HTTPServer) ListStoredDashboards(c *models.ReqContext) Response {
	canvasService := canvasstorage.GetCanvasStorageService()
	if canvasService == nil {
		return Error(500, "Canvas storage service not available", nil)
	}

	dashboards, err := canvasService.ListDashboards()
	if err != nil {
		hs.log.Error("Failed to list stored dashboards", "error", err)
		return Error(500, "Failed to list stored dashboards", err)
	}

	return JSON(200, util.DynMap{
		"success":    true,
		"dashboards": dashboards,
		"count":      len(dashboards),
	})
}
