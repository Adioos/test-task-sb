package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/Adioos/test-task-sb/internal/models"
	"github.com/Adioos/test-task-sb/internal/repository"
)

type SubscriptionHandler struct {
	repo repository.SubscriptionRepository
	log  *slog.Logger
}

func NewSubscriptionHandler(repo repository.SubscriptionRepository, log *slog.Logger) *SubscriptionHandler {
	return &SubscriptionHandler{repo: repo, log: log}
}

// SubscriptionRequest — тело запроса на создание/обновление подписки.
// user_id, start_date и end_date приходят строками, чтобы при ошибке
// парсинга можно было указать конкретное поле и причину в ErrorDetail.Fields.
type SubscriptionRequest struct {
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	UserID      string `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string `json:"start_date" example:"07-2025"`
	EndDate     string `json:"end_date,omitempty" example:"12-2025"`
}

// SubscriptionResponse — единый конверт ответа с одной подпиской.
type SubscriptionResponse struct {
	Data models.Subscription `json:"data"`
}

// SubscriptionListResponse — единый конверт ответа со списком подписок.
type SubscriptionListResponse struct {
	Data []models.Subscription `json:"data"`
}

// TotalResponse — полезная нагрузка ответа на подсчёт суммы подписок.
type TotalResponse struct {
	Total int `json:"total" example:"4800"`
}

// TotalAPIResponse — единый конверт ответа для подсчёта суммы подписок.
type TotalAPIResponse struct {
	Data TotalResponse `json:"data"`
}

// ErrorDetail описывает причину ошибки. Fields заполняется только при ошибках
// валидации входных данных (400) — ключ - имя поля/параметра, значение -
// причина, по которой оно не прошло проверку.
type ErrorDetail struct {
	Message string            `json:"message" example:"validation failed"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// APIError — единый конверт ответа с ошибкой для всех ручек.
type APIError struct {
	Error ErrorDetail `json:"error"`
}

// decodeSubscriptionRequest разбирает и валидирует тело запроса.
// err != nil означает, что JSON синтаксически некорректен или не соответствует
// схеме (например, price не число) — это отдельно от ошибок валидации полей,
// которые возвращаются в fields (пустая карта означает, что данные валидны).
func decodeSubscriptionRequest(r *http.Request) (sub *models.Subscription, fields map[string]string, err error) {
	var req SubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, nil, err
	}

	sub = &models.Subscription{}
	fields = map[string]string{}

	if req.ServiceName == "" {
		fields["service_name"] = "обязательное поле"
	} else {
		sub.ServiceName = req.ServiceName
	}

	if req.Price <= 0 {
		fields["price"] = "должно быть положительным целым числом (рубли)"
	} else {
		sub.Price = req.Price
	}

	switch id, err := uuid.Parse(req.UserID); {
	case req.UserID == "":
		fields["user_id"] = "обязательное поле"
	case err != nil:
		fields["user_id"] = "невалидный UUID: " + err.Error()
	case id == uuid.Nil:
		fields["user_id"] = "не может быть нулевым UUID"
	default:
		sub.UserID = id
	}

	switch my, err := models.ParseMonthYear(req.StartDate); {
	case req.StartDate == "":
		fields["start_date"] = "обязательное поле, формат MM-YYYY"
	case err != nil:
		fields["start_date"] = err.Error()
	default:
		sub.StartDate = my
	}

	if req.EndDate != "" {
		my, err := models.ParseMonthYear(req.EndDate)
		if err != nil {
			fields["end_date"] = err.Error()
		} else {
			sub.EndDate = &my
		}
	}

	return sub, fields, nil
}

// Create godoc
//
//	@Summary		Создать подписку
//	@Description	Создаёт новую запись о подписке пользователя
//	@Tags			subscriptions
//	@Accept			json
//	@Produce		json
//	@Param			input	body		SubscriptionRequest	true	"Данные подписки"
//	@Success		201		{object}	SubscriptionResponse
//	@Failure		400		{object}	APIError
//	@Failure		429		{object}	APIError
//	@Failure		500		{object}	APIError
//	@Router			/subscriptions [post]
func (h *SubscriptionHandler) Create(w http.ResponseWriter, r *http.Request) {
	sub, fields, err := decodeSubscriptionRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "тело запроса не является валидным JSON: "+err.Error())
		return
	}
	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}

	if err := h.repo.Create(r.Context(), sub); err != nil {
		h.log.Error("failed to create subscription", "error", err)
		writeError(w, http.StatusInternalServerError, "не удалось создать подписку")
		return
	}

	writeJSON(w, http.StatusCreated, SubscriptionResponse{Data: *sub})
}

// Get godoc
//
//	@Summary		Получить подписку
//	@Description	Возвращает подписку по id
//	@Tags			subscriptions
//	@Produce		json
//	@Param			id	path		string	true	"ID подписки (UUID)"
//	@Success		200	{object}	SubscriptionResponse
//	@Failure		400	{object}	APIError
//	@Failure		404	{object}	APIError
//	@Failure		429	{object}	APIError
//	@Failure		500	{object}	APIError
//	@Router			/subscriptions/{id} [get]
func (h *SubscriptionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeValidationError(w, map[string]string{"id": "невалидный UUID: " + err.Error()})
		return
	}

	sub, err := h.repo.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "подписка не найдена")
		return
	}
	if err != nil {
		h.log.Error("failed to get subscription", "error", err, "id", id)
		writeError(w, http.StatusInternalServerError, "не удалось получить подписку")
		return
	}

	writeJSON(w, http.StatusOK, SubscriptionResponse{Data: *sub})
}

// Update godoc
//
//	@Summary		Обновить подписку
//	@Description	Полностью обновляет запись о подписке по id
//	@Tags			subscriptions
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string				true	"ID подписки (UUID)"
//	@Param			input	body		SubscriptionRequest	true	"Данные подписки"
//	@Success		200		{object}	SubscriptionResponse
//	@Failure		400		{object}	APIError
//	@Failure		404		{object}	APIError
//	@Failure		429		{object}	APIError
//	@Failure		500		{object}	APIError
//	@Router			/subscriptions/{id} [put]
func (h *SubscriptionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeValidationError(w, map[string]string{"id": "невалидный UUID: " + err.Error()})
		return
	}

	sub, fields, err := decodeSubscriptionRequest(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "тело запроса не является валидным JSON: "+err.Error())
		return
	}
	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}
	sub.ID = id

	if err := h.repo.Update(r.Context(), sub); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "подписка не найдена")
			return
		}
		h.log.Error("failed to update subscription", "error", err, "id", id)
		writeError(w, http.StatusInternalServerError, "не удалось обновить подписку")
		return
	}

	writeJSON(w, http.StatusOK, SubscriptionResponse{Data: *sub})
}

// Delete godoc
//
//	@Summary		Удалить подписку
//	@Description	Удаляет запись о подписке по id. Тело ответа отсутствует (204 No Content).
//	@Tags			subscriptions
//	@Param			id	path	string	true	"ID подписки (UUID)"
//	@Success		204	"No Content"
//	@Failure		400	{object}	APIError
//	@Failure		404	{object}	APIError
//	@Failure		429	{object}	APIError
//	@Failure		500	{object}	APIError
//	@Router			/subscriptions/{id} [delete]
func (h *SubscriptionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeValidationError(w, map[string]string{"id": "невалидный UUID: " + err.Error()})
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, "подписка не найдена")
			return
		}
		h.log.Error("failed to delete subscription", "error", err, "id", id)
		writeError(w, http.StatusInternalServerError, "не удалось удалить подписку")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// List godoc
//
//	@Summary		Список подписок
//	@Description	Возвращает список подписок с опциональной фильтрацией по пользователю и пагинацией
//	@Tags			subscriptions
//	@Produce		json
//	@Param			user_id	query		string	false	"Фильтр по ID пользователя (UUID)"		Example(60601fee-2bf1-4721-ae6f-7636e79a0cba)
//	@Param			limit	query		int		false	"Ограничение количества записей"		Example(10)
//	@Param			offset	query		int		false	"Смещение"								Example(0)
//	@Success		200		{object}	SubscriptionListResponse
//	@Failure		400		{object}	APIError
//	@Failure		429		{object}	APIError
//	@Failure		500		{object}	APIError
//	@Router			/subscriptions [get]
func (h *SubscriptionHandler) List(w http.ResponseWriter, r *http.Request) {
	var filter repository.ListFilter
	fields := map[string]string{}

	if raw := r.URL.Query().Get("user_id"); raw != "" {
		userID, err := uuid.Parse(raw)
		if err != nil {
			fields["user_id"] = "невалидный UUID: " + err.Error()
		} else {
			filter.UserID = &userID
		}
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 0 {
			fields["limit"] = "должно быть неотрицательным целым числом"
		} else {
			filter.Limit = limit
		}
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		offset, err := strconv.Atoi(raw)
		if err != nil || offset < 0 {
			fields["offset"] = "должно быть неотрицательным целым числом"
		} else {
			filter.Offset = offset
		}
	}
	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}

	subs, err := h.repo.List(r.Context(), filter)
	if err != nil {
		h.log.Error("failed to list subscriptions", "error", err)
		writeError(w, http.StatusInternalServerError, "не удалось получить список подписок")
		return
	}

	writeJSON(w, http.StatusOK, SubscriptionListResponse{Data: subs})
}

// Total godoc
//
//	@Summary		Суммарная стоимость подписок
//	@Description	Считает суммарную стоимость всех подписок за период с фильтрацией по пользователю и названию подписки
//	@Tags			subscriptions
//	@Produce		json
//	@Param			from			query		string	true	"Начало периода (MM-YYYY)"				Example(01-2025)
//	@Param			to				query		string	true	"Конец периода (MM-YYYY)"				Example(12-2025)
//	@Param			user_id			query		string	false	"Фильтр по ID пользователя (UUID)"		Example(60601fee-2bf1-4721-ae6f-7636e79a0cba)
//	@Param			service_name	query		string	false	"Фильтр по названию подписки"			Example(Yandex Plus)
//	@Success		200				{object}	TotalAPIResponse
//	@Failure		400				{object}	APIError
//	@Failure		429				{object}	APIError
//	@Failure		500				{object}	APIError
//	@Router			/subscriptions/total [get]
func (h *SubscriptionHandler) Total(w http.ResponseWriter, r *http.Request) {
	fromRaw := r.URL.Query().Get("from")
	toRaw := r.URL.Query().Get("to")

	fields := map[string]string{}
	from := parseMonthYearParam(fromRaw, fields, "from")
	to := parseMonthYearParam(toRaw, fields, "to")
	if len(fields) > 0 {
		writeValidationError(w, fields)
		return
	}
	if time.Time(to).Before(time.Time(from)) {
		writeValidationError(w, map[string]string{"to": "не может быть раньше, чем from"})
		return
	}

	filter := repository.TotalFilter{From: from, To: to}

	if raw := r.URL.Query().Get("user_id"); raw != "" {
		userID, err := uuid.Parse(raw)
		if err != nil {
			writeValidationError(w, map[string]string{"user_id": "невалидный UUID: " + err.Error()})
			return
		}
		filter.UserID = &userID
	}
	if raw := r.URL.Query().Get("service_name"); raw != "" {
		filter.ServiceName = &raw
	}

	total, err := h.repo.Total(r.Context(), filter)
	if err != nil {
		h.log.Error("failed to calculate subscriptions total", "error", err)
		writeError(w, http.StatusInternalServerError, "не удалось посчитать сумму подписок")
		return
	}

	writeJSON(w, http.StatusOK, TotalAPIResponse{Data: TotalResponse{Total: total}})
}

// parseMonthYearParam парсит обязательный query-параметр в формате MM-YYYY,
// записывая описание ошибки в fields[name] при пустом/невалидном значении.
func parseMonthYearParam(raw string, fields map[string]string, name string) models.MonthYear {
	if raw == "" {
		fields[name] = "обязательный параметр, формат MM-YYYY"
		return models.MonthYear{}
	}
	my, err := models.ParseMonthYear(raw)
	if err != nil {
		fields[name] = err.Error()
		return models.MonthYear{}
	}
	return my
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIError{Error: ErrorDetail{Message: message}})
}

func writeValidationError(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusBadRequest, APIError{Error: ErrorDetail{Message: "validation failed", Fields: fields}})
}
