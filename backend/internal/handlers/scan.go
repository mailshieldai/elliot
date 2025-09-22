package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/mailshieldai/eliot/backend/internal/models"
	"github.com/mailshieldai/eliot/backend/internal/services"
	"github.com/mailshieldai/eliot/backend/internal/utils"
)

type ScanHandler struct {
	svc   *services.ScanService
	queue *services.QueueService
	rep   *services.Reporter
}

func NewScanHandler(svc *services.ScanService) *ScanHandler {
	return &ScanHandler{svc: svc}
}

func (h *ScanHandler) WithQueue(q *services.QueueService) *ScanHandler {
	h.queue = q
	return h
}

func (h *ScanHandler) WithReporter(r *services.Reporter) *ScanHandler {
	h.rep = r
	return h
}

type startScanRequest struct {
	Target string `json:"target"`
	Depth  int    `json:"depth"`
	// Optional priority: high|medium|low (default: medium)
	Priority string `json:"priority"`
}

func (h *ScanHandler) StartScan(c *fiber.Ctx) error {
    var req startScanRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(http.StatusBadRequest, "invalid json body")
    }
	if req.Target == "" {
		return fiber.NewError(http.StatusBadRequest, "target is required")
	}
	host, ok := utils.ValidateTargetDomain(req.Target)
	if !ok {
		return fiber.NewError(http.StatusBadRequest, "invalid target domain or url")
	}

	id := uuid.New().String()
	if h.queue != nil {
		// Enqueue via Redis/asynq
		pr := services.Priority(req.Priority)
		if pr == "" {
			pr = services.PriorityMedium
		}
		if _, err := h.queue.SubmitScan(c.Context(), id, host, req.Depth, pr); err != nil {
			return err
		}
	} else {
		// Legacy in-process execution
		if err := h.svc.StartScan(c.Context(), id, host, req.Depth); err != nil {
			return err
		}
	}
	return c.Status(http.StatusAccepted).JSON(fiber.Map{
		"id":       id,
		"target":   host,
		"status":   "queued",
		"queuedAt": time.Now().UTC(),
		"pollUrls": fiber.Map{
			"status":  "/api/scan/" + id + "/status",
			"results": "/api/scan/" + id + "/results",
		},
	})
}

func (h *ScanHandler) GetScanStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(http.StatusBadRequest, "missing id")
	}
	s, ok := h.svc.GetScan(id)
	if !ok {
		return fiber.NewError(http.StatusNotFound, "scan not found")
	}
	return c.JSON(models.ToPublicStatus(s))
}

func (h *ScanHandler) GetScanResults(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(http.StatusBadRequest, "missing id")
	}
	res, err := h.svc.GetResults(id)
	if err != nil {
		return err
	}
	return c.JSON(res)
}

// GetScanReport returns an HTML or PDF report. Use query param format=html|pdf|json (default html).
func (h *ScanHandler) GetScanReport(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return fiber.NewError(http.StatusBadRequest, "missing id")
	}
	res, err := h.svc.GetResults(id)
	if err != nil {
		return err
	}
	if h.rep == nil {
		h.rep = services.NewReporter()
	}
	format := strings.ToLower(c.Query("format", "html"))
	switch format {
	case "json":
		return c.Type("application/json").JSON(res)
	case "pdf":
		html, err := h.rep.Generate(c.Context(), res)
		if err != nil {
			return err
		}
		// try to produce PDF to temp file
		tmp := os.TempDir() + "/report-" + id + ".pdf"
		if err := h.rep.SavePDF(html, tmp); err != nil {
			// fall back to HTML
			return c.Type("text/html").SendString(html)
		}
		b, err := os.ReadFile(tmp)
		if err != nil {
			return c.Type("text/html").SendString(html)
		}
		_ = os.Remove(tmp)
		c.Set("Content-Disposition", "inline; filename=report-"+id+".pdf")
		return c.Type("application/pdf").Send(b)
	default:
		html, err := h.rep.Generate(c.Context(), res)
		if err != nil {
			return err
		}
		return c.Type("text/html").SendString(html)
	}
}
