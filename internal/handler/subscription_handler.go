package handler

import (
	"time"
	"encoding/json"
	"net/http"
	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"
	
	"subscriptions-service/internal/model"
	"subscriptions-service/internal/service"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(s *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: s}
}

// @Summary Create subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param input body model.CreateSubscriptionRequest true "CreateSubscriptionRequest"
// @Success 201
// @Failure 400
// @Failure 500
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "invalid date format, expected MM-YYYY", http.StatusBadRequest)
		return
	}

	sub := model.Subscription{
		ID:          uuid.New().String(),
		UserID:      req.UserID,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		StartDate:   startDate,
	}

	err = h.service.Create(r.Context(), &sub)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
// @Summary Get subscription
// @Tags subscriptions
// @Produce json
// @Param id path string true "subscription ID"
// @Success 200 {object} model.Subscription
// @Failure 404
// @Failure 500
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	sub, err := h.service.Get(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(sub)
}

// @Summary Update subscription
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "subscription ID"
// @Param input body model.Subscription true "subscription"
// @Success 200 {object} model.Subscription
// @Failure 400
// @Failure 500
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var sub model.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	sub.ID = id

	if err := h.service.Update(r.Context(), &sub); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(sub)
}

// @Summary Delete subscription
// @Tags subscriptions
// @Param id path string true "subscription ID"
// @Success 204
// @Failure 500
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// @Summary List subscriptions
// @Tags subscriptions
// @Produce json
// @Success 200 {array} model.Subscription
// @Failure 500
// @Router /subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	subs, err := h.service.List(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(subs)
}

// @Summary Calculate total subscription cost
// @Tags subscriptions
// @Produce json
// @Param user_id query string true "user ID"
// @Param service_name query string true "service name"
// @Param from query string true "from date (MM-YYYY)"
// @Success 200 {object} map[string]int "total cost"
// @Failure 500
// @Router /subscriptions/total [get]
func (h *SubscriptionHandler) Total(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	from := r.URL.Query().Get("from")

	total, err := h.service.Total(r.Context(), userID, serviceName, from)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]int{"total": total})
}