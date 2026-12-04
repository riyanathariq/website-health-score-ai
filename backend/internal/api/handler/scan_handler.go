package handler

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/website-health-score-ai/backend/internal/domain"
	"github.com/website-health-score-ai/backend/internal/export"
	"github.com/website-health-score-ai/backend/internal/service"
)

type ScanHandler struct {
	scanService *service.ScanService
	exporter    *export.Exporter
}

func NewScanHandler(scanService *service.ScanService) *ScanHandler {
	return &ScanHandler{
		scanService: scanService,
		exporter:    export.NewExporter(),
	}
}

func (h *ScanHandler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.POST("/scan", h.CreateScan)
		api.GET("/scan/stream", h.StreamScan)
		api.GET("/scan/:id", h.GetScan)
		api.GET("/scan/:id/export/:format", h.ExportScan)
	}
	r.GET("/health", h.Health)
}

func (h *ScanHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "website-health-score-ai"})
}

func (h *ScanHandler) CreateScan(c *gin.Context) {
	var req domain.ScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
		return
	}

	report, err := h.scanService.StartScan(c.Request.Context(), req.URL, nil)
	if errors.Is(err, service.ErrScannerBusy) {
		c.Header("Retry-After", "5")
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, report)
}

func (h *ScanHandler) GetScan(c *gin.Context) {
	id := c.Param("id")
	report, ok := h.scanService.GetScan(c.Request.Context(), id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "scan not found"})
		return
	}
	c.JSON(http.StatusOK, report)
}

func (h *ScanHandler) StreamScan(c *gin.Context) {
	var req domain.ScanRequest
	req.URL = c.Query("url")
	if req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url query parameter is required"})
		return
	}

	origin := c.GetHeader("Origin")
	if origin != "" {
		c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
		return
	}

	writeSSE := func(eventType string, data interface{}) {
		c.SSEvent(eventType, data)
		flusher.Flush()
	}

	writeSSE("progress", domain.ScanProgressEvent{
		Stage: "Starting scan...", Message: "Initializing", Progress: 1,
	})

	report, err := h.scanService.StartScan(c.Request.Context(), req.URL, func(ev domain.ScanProgressEvent) {
		writeSSE("progress", ev)
	})
	if err != nil {
		writeSSE("error", gin.H{"error": err.Error()})
		return
	}

	writeSSE("complete", report)
}

func (h *ScanHandler) ExportScan(c *gin.Context) {
	id := c.Param("id")
	format := c.Param("format")

	report, ok := h.scanService.GetScan(c.Request.Context(), id)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "scan not found"})
		return
	}

	var data []byte
	var err error
	var contentType string
	filename := fmt.Sprintf("health-report-%s", id)

	switch format {
	case "json":
		data, err = h.exporter.ToJSON(report)
		contentType = "application/json"
		filename += ".json"
	case "markdown", "md":
		data, err = h.exporter.ToMarkdown(report)
		contentType = "text/markdown"
		filename += ".md"
	case "csv":
		data, err = h.exporter.ToCSV(report)
		contentType = "text/csv"
		filename += ".csv"
	case "pdf":
		data, err = h.exporter.ToPDF(report)
		contentType = "application/pdf"
		filename += ".pdf"
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported format; use json, markdown, csv, or pdf"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Data(http.StatusOK, contentType, data)
}

// Ensure unused import guard
var _ = io.Discard
