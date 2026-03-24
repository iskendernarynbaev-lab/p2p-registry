package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/iskendernarynbaev-lab/p2p-registry/internal/repository"
	"github.com/iskendernarynbaev-lab/p2p-registry/internal/service"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Handler struct {
	svc service.NodeService
}

func NewHandler(svc service.NodeService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /nodes", h.postNode)
	mux.HandleFunc("GET /nodes/{user_id}", h.getNodesByUserID)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
	return withMiddleware(mux)
}

type postNodeRequest struct {
	UserID    string `json:"user_id"`
	DeviceID  string `json:"device_id"`
	PublicKey string `json:"public_key"`
}

type postNodeResponse struct {
	UserID   string `json:"user_id"`
	DeviceID string `json:"device_id"`
	Status   string `json:"status"`
}

type getNodesResponse struct {
	UserID string     `json:"user_id"`
	Nodes  []nodeView `json:"nodes"`
}

type nodeView struct {
	DeviceID  string `json:"device_id"`
	PublicKey string `json:"public_key"`
	UpdatedAt string `json:"updated_at"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type healthResponse struct {
	Status string `json:"status"`
}

// health godoc
// @Summary Health check
// @Description Returns service liveness status.
// @Tags health
// @Produce json
// @Success 200 {object} healthResponse
// @Router /health [get]
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

// postNode godoc
// @Summary Register or update node public key
// @Description Creates node entry for user/device pair or updates the existing public key.
// @Tags nodes
// @Accept json
// @Produce json
// @Param request body postNodeRequest true "Node registration payload"
// @Success 200 {object} postNodeResponse
// @Failure 400 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /nodes [post]
func (h *Handler) postNode(w http.ResponseWriter, r *http.Request) {
	var req postNodeRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	if err := h.svc.UpsertNode(r.Context(), req.UserID, req.DeviceID, req.PublicKey); err != nil {
		switch {
		case errors.Is(err, service.ErrUserIDRequired),
			errors.Is(err, service.ErrUserIDMustStartWithAt),
			errors.Is(err, service.ErrUserIDMustContainColon),
			errors.Is(err, service.ErrDeviceIDRequired),
			errors.Is(err, service.ErrDeviceIDTooLong),
			errors.Is(err, service.ErrPublicKeyRequired),
			errors.Is(err, service.ErrPublicKeyTooShort),
			errors.Is(err, service.ErrPublicKeyTooLong):
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, postNodeResponse{
		UserID:   req.UserID,
		DeviceID: req.DeviceID,
		Status:   "ok",
	})
}

// getNodesByUserID godoc
// @Summary Get all user node keys
// @Description Returns all device public keys for the specified user_id.
// @Tags nodes
// @Produce json
// @Param user_id path string true "User ID (URL-encoded)" example(@alice:example.com)
// @Success 200 {object} getNodesResponse
// @Failure 404 {object} errorResponse
// @Failure 500 {object} errorResponse
// @Router /nodes/{user_id} [get]
func (h *Handler) getNodesByUserID(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("user_id")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid user_id path"})
		return
	}

	nodes, err := h.svc.GetNodesByUserID(r.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeJSON(w, http.StatusNotFound, errorResponse{Error: "user not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	resp := getNodesResponse{
		UserID: userID,
		Nodes:  make([]nodeView, 0, len(nodes)),
	}
	for _, node := range nodes {
		resp.Nodes = append(resp.Nodes, nodeView{
			DeviceID:  node.DeviceID,
			PublicKey: node.PublicKey,
			UpdatedAt: node.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
