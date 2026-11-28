package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"

	"device-registry/internal/domain"
	"device-registry/internal/repository"
)

type DeviceHandler struct {
	repo repository.DeviceRepository
	next atomic.Uint64
}

func NewDeviceHandler(repo repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{repo: repo}
}

type createDeviceRequest struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Type      string `json:"type"`
	Status    string `json:"status"`
}

func (h *DeviceHandler) List(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, h.repo.GetAll())
}

func (h *DeviceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.IPAddress = strings.TrimSpace(req.IPAddress)
	req.Type = strings.TrimSpace(req.Type)
	if req.Name == "" || req.IPAddress == "" || req.Type == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "name, ip_address and type are required",
		})
		return
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "offline"
	}

	device := domain.Device{
		ID:        fmt.Sprintf("dev-%03d", h.next.Add(1)),
		Name:      req.Name,
		IPAddress: req.IPAddress,
		Type:      req.Type,
		Status:    status,
		UpdatedAt: time.Now().UTC(),
	}
	if err := h.repo.Create(device); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, device)
}

func (h *DeviceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	device, exists := h.repo.GetByID(id)
	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": fmt.Sprintf("device %q not found", id),
		})
		return
	}

	writeJSON(w, http.StatusOK, device)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
