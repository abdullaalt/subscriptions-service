package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"subscriptions-service/internal/domain/api"
	"subscriptions-service/internal/service"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type SubscriptionHandler struct {
	service *service.SubscriptionService
}

func NewSubscriptionHandler(service *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{service: service}
}

// CreateSubscription создает новую подписку
// @Summary Создать подписку
// @Description Создает новую запись подписки
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param subscription body api.Subscription true "Данные подписки"
// @Success 201 {object} api.Subscription
// @Failure 400 {object} api.ErrorResponse
// @Router /subscriptions [post]
func (h *SubscriptionHandler) CreateSubscription(w http.ResponseWriter, r *http.Request) {

	var req CreateSubscriptionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "Invalid start date format", http.StatusBadRequest)
	}

	var endDatePtr *time.Time
	if req.EndDate != nil {
		endDate, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			http.Error(w, "Invalid end date format", http.StatusBadRequest)
		}

		endDatePtr = &endDate
	}

	subscription := api.Subscription{
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDatePtr,
	}

	if endDatePtr != nil {
		subscription.EndDate = endDatePtr
	}

	id, err := h.service.CreateSubscription(r.Context(), subscription)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]string{
		"id": id.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)

}

// GetSubscriptionByID возвращает подписку по её уникальному идентификатору (UUID)
// @Summary Получить подписку по ID
// @Description Возвращает полную информацию о подписке, найденной по UUID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 200 {object} api.Subscription "Информация о подписке"
// @Failure 400 {object} api.ErrorResponse "Неверный формат UUID или отсутствует параметр"
// @Failure 404 {object} api.ErrorResponse "Подписка с таким ID не найдена"
// @Router /subscriptions/{id} [get]
func (h *SubscriptionHandler) GetSubscriptionByID(w http.ResponseWriter, r *http.Request) {

	id, err := h.getIDFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	subscription, err := h.service.GetSubscriptionByID(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscription)

}

// UpdateSubscription обновляет существующую подписку
// @Summary Обновить подписку
// @Description Обновляет данные подписки по ID
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID подписки"
// @Param subscription body api.Subscription true "Новые данные подписки"
// @Success 200 {object} api.Subscription
// @Failure 400 {object} api.ErrorResponse
// @Failure 404 {object} api.ErrorResponse
// @Router /subscriptions/{id} [put]
func (h *SubscriptionHandler) UpdateSubscription(w http.ResponseWriter, r *http.Request) {

	id, err := h.getIDFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req UpdateSubscriptionRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
	}

	startDate, err := time.Parse("01-2006", req.StartDate)
	if err != nil {
		http.Error(w, "Invalid start date format", http.StatusBadRequest)
	}

	var endDatePtr *time.Time
	if req.EndDate != nil {
		endDate, err := time.Parse("01-2006", *req.EndDate)
		if err != nil {
			http.Error(w, "Invalid end date format", http.StatusBadRequest)
		}

		endDatePtr = &endDate
	}

	subscription := api.Subscription{
		ID:          id,
		ServiceName: req.ServiceName,
		Price:       req.Price,
		UserID:      req.UserID,
		StartDate:   startDate,
		EndDate:     endDatePtr,
	}

	if endDatePtr != nil {
		subscription.EndDate = endDatePtr
	}

	err = h.service.UpdateSubscription(r.Context(), subscription)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

// DeleteSubscription удаляет подписку по её уникальному идентификатору (UUID)
// @Summary Удалить подписку
// @Description Удаляет запись подписки по UUID
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID подписки"
// @Success 204 "Подписка успешно удалена, без содержимого в ответе"
// @Failure 400 {object} api.ErrorResponse "Неверный формат UUID или отсутствует параметр"
// @Failure 404 {object} api.ErrorResponse "Подписка с таким ID не найдена"
// @Router /subscriptions/{id} [delete]
func (h *SubscriptionHandler) DeleteSubscription(w http.ResponseWriter, r *http.Request) {

	id, err := h.getIDFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.service.DeleteSubscription(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

// ListSubscriptions возвращает список всех подписок
// @Summary Получить список подписок
// @Description Возвращает все подписки без фильтрации
// @Tags subscriptions
// @Produce json
// @Success 200 {array} api.Subscription
// @Router /subscriptions [get]
func (h *SubscriptionHandler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {

	subscriptions, err := h.service.ListSubscriptions(r.Context())

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subscriptions)

}

// TotalPrice подсчитывает суммарную стоимость подписок за период с фильтрами
// @Summary Подсчитать сумму подписок
// @Description Возвращает суммарную стоимость подписок за период с фильтрацией по user_id и service_name
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID пользователя"
// @Param service_name query string false "Название сервиса"
// @Param from query string true "Дата начала периода в формате YYYY-MM"
// @Param to query string true "Дата конца периода в формате YYYY-MM"
// @Success 200 {object} map[string]int "Общая сумма подписок"
// @Failure 400 {object} api.ErrorResponse
// @Router /subscriptions/total_price [get]
func (h *SubscriptionHandler) TotalPrice(w http.ResponseWriter, r *http.Request) {

	q := r.URL.Query()

	userIdStr := q.Get("user_id")
	var userID uuid.UUID
	var err error

	if userIdStr != "" {
		userID, err = uuid.Parse(userIdStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	serviceName := q.Get("service_name")
	toStr := q.Get("to")
	var to time.Time
	if toStr != "" {
		to, err = time.Parse("2006-01", toStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	fromStr := q.Get("from")
	var from time.Time
	if fromStr != "" {
		from, err = time.Parse("2006-01-02", fromStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	total, err := h.service.TotalPrice(r.Context(), &userID, &serviceName, from, to)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]int{
		"total_price": total,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *SubscriptionHandler) getIDFromRequest(r *http.Request) (uuid.UUID, error) {
	vars := mux.Vars(r)
	idStr, ok := vars["id"]

	if !ok {
		return uuid.Nil, errors.New("missing id parameter")
	}

	id, err := uuid.Parse(idStr)

	if err != nil {
		return uuid.Nil, errors.New("invalid uuid format")
	}

	return id, nil
}
