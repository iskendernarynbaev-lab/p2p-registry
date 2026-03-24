package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"p2pregistry/internal/repository"
	"p2pregistry/internal/service"
)

type Handler struct {
	svc *service.NodeService
}

func NewHandler(svc *service.NodeService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /nodes", h.postNode)
	mux.HandleFunc("GET /nodes/{user_id}", h.getNodesByUserID)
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

func (h *Handler) postNode(w http.ResponseWriter, r *http.Request) {
	var req postNodeRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid json"})
		return
	}

	if err := h.svc.UpsertNode(r.Context(), req.UserID, req.DeviceID, req.PublicKey); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUserID),
			errors.Is(err, service.ErrInvalidDeviceID),
			errors.Is(err, service.ErrInvalidPublicKey):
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
