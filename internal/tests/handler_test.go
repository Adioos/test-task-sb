package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/Adioos/test-task-sb/internal/handler"
	"github.com/Adioos/test-task-sb/internal/models"
	"github.com/Adioos/test-task-sb/internal/repository"
)

// fakeRepo — тестовая реализация repository.SubscriptionRepository без БД.
type fakeRepo struct {
	createFn  func(ctx context.Context, s *models.Subscription) error
	getByIDFn func(ctx context.Context, id uuid.UUID) (*models.Subscription, error)
	updateFn  func(ctx context.Context, s *models.Subscription) error
	deleteFn  func(ctx context.Context, id uuid.UUID) error
	listFn    func(ctx context.Context, filter repository.ListFilter) ([]models.Subscription, error)
	totalFn   func(ctx context.Context, filter repository.TotalFilter) (int, error)
}

func (f *fakeRepo) Create(ctx context.Context, s *models.Subscription) error {
	return f.createFn(ctx, s)
}

func (f *fakeRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Subscription, error) {
	return f.getByIDFn(ctx, id)
}

func (f *fakeRepo) Update(ctx context.Context, s *models.Subscription) error {
	return f.updateFn(ctx, s)
}

func (f *fakeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return f.deleteFn(ctx, id)
}

func (f *fakeRepo) List(ctx context.Context, filter repository.ListFilter) ([]models.Subscription, error) {
	return f.listFn(ctx, filter)
}

func (f *fakeRepo) Total(ctx context.Context, filter repository.TotalFilter) (int, error) {
	return f.totalFn(ctx, filter)
}

func newTestHandler(repo repository.SubscriptionRepository) *handler.SubscriptionHandler {
	return handler.NewSubscriptionHandler(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("failed to decode response body %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestSubscriptionHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &fakeRepo{
			createFn: func(_ context.Context, s *models.Subscription) error {
				s.ID = uuid.New()
				return nil
			},
		}
		h := newTestHandler(repo)

		body := `{"service_name":"Yandex Plus","price":400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusCreated, rec.Body.String())
		}
		got := decodeBody[handler.SubscriptionResponse](t, rec)
		if got.Data.ID == uuid.Nil || got.Data.ServiceName != "Yandex Plus" || got.Data.Price != 400 {
			t.Errorf("unexpected response body: %+v", got)
		}
	})

	t.Run("invalid json body", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", bytes.NewBufferString(`not json`))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("missing required fields", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		body := `{"service_name":"","price":0,"user_id":"00000000-0000-0000-0000-000000000000","start_date":"07-2025"}`
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		repo := &fakeRepo{
			createFn: func(_ context.Context, s *models.Subscription) error {
				return errors.New("db is down")
			},
		}
		h := newTestHandler(repo)
		body := `{"service_name":"Netflix","price":999,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`
		req := httptest.NewRequest(http.MethodPost, "/subscriptions", bytes.NewBufferString(body))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
	})
}

func TestSubscriptionHandler_Get(t *testing.T) {
	id := uuid.New()

	t.Run("found", func(t *testing.T) {
		repo := &fakeRepo{
			getByIDFn: func(_ context.Context, gotID uuid.UUID) (*models.Subscription, error) {
				if gotID != id {
					t.Errorf("GetByID called with %s, want %s", gotID, id)
				}
				return &models.Subscription{ID: id, ServiceName: "Spotify", Price: 169}, nil
			},
		}
		h := newTestHandler(repo)

		req := httptest.NewRequest(http.MethodGet, "/subscriptions/"+id.String(), nil)
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Get(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decodeBody[handler.SubscriptionResponse](t, rec)
		if got.Data.ID != id {
			t.Errorf("got id %s, want %s", got.Data.ID, id)
		}
	})

	t.Run("invalid id", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/not-a-uuid", nil)
		req.SetPathValue("id", "not-a-uuid")
		rec := httptest.NewRecorder()

		h.Get(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo := &fakeRepo{
			getByIDFn: func(context.Context, uuid.UUID) (*models.Subscription, error) {
				return nil, repository.ErrNotFound
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/"+id.String(), nil)
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Get(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestSubscriptionHandler_Update(t *testing.T) {
	id := uuid.New()
	body := `{"service_name":"Yandex Plus","price":500,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","start_date":"07-2025"}`

	t.Run("not found", func(t *testing.T) {
		repo := &fakeRepo{
			updateFn: func(context.Context, *models.Subscription) error {
				return repository.ErrNotFound
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodPut, "/subscriptions/"+id.String(), bytes.NewBufferString(body))
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})

	t.Run("success", func(t *testing.T) {
		repo := &fakeRepo{
			updateFn: func(_ context.Context, s *models.Subscription) error {
				if s.ID != id {
					t.Errorf("Update called with id %s, want %s", s.ID, id)
				}
				return nil
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodPut, "/subscriptions/"+id.String(), bytes.NewBufferString(body))
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Update(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
	})
}

func TestSubscriptionHandler_Delete(t *testing.T) {
	id := uuid.New()

	t.Run("success", func(t *testing.T) {
		repo := &fakeRepo{
			deleteFn: func(_ context.Context, gotID uuid.UUID) error {
				if gotID != id {
					t.Errorf("Delete called with %s, want %s", gotID, id)
				}
				return nil
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodDelete, "/subscriptions/"+id.String(), nil)
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
		}
	})

	t.Run("not found", func(t *testing.T) {
		repo := &fakeRepo{
			deleteFn: func(context.Context, uuid.UUID) error {
				return repository.ErrNotFound
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodDelete, "/subscriptions/"+id.String(), nil)
		req.SetPathValue("id", id.String())
		rec := httptest.NewRecorder()

		h.Delete(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestSubscriptionHandler_List(t *testing.T) {
	t.Run("success with filters", func(t *testing.T) {
		userID := uuid.New()
		var gotFilter repository.ListFilter
		repo := &fakeRepo{
			listFn: func(_ context.Context, filter repository.ListFilter) ([]models.Subscription, error) {
				gotFilter = filter
				return []models.Subscription{{ID: uuid.New()}}, nil
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/subscriptions?user_id="+userID.String()+"&limit=10&offset=5", nil)
		rec := httptest.NewRecorder()

		h.List(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotFilter.UserID == nil || *gotFilter.UserID != userID {
			t.Errorf("UserID filter = %v, want %s", gotFilter.UserID, userID)
		}
		if gotFilter.Limit != 10 || gotFilter.Offset != 5 {
			t.Errorf("Limit/Offset = %d/%d, want 10/5", gotFilter.Limit, gotFilter.Offset)
		}
	})

	t.Run("invalid user_id", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions?user_id=not-a-uuid", nil)
		rec := httptest.NewRecorder()

		h.List(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("invalid limit", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions?limit=-1", nil)
		rec := httptest.NewRecorder()

		h.List(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}

func TestSubscriptionHandler_Total(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotFilter repository.TotalFilter
		repo := &fakeRepo{
			totalFn: func(_ context.Context, filter repository.TotalFilter) (int, error) {
				gotFilter = filter
				return 1200, nil
			},
		}
		h := newTestHandler(repo)
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/total?from=01-2025&to=12-2025&service_name=Netflix", nil)
		rec := httptest.NewRecorder()

		h.Total(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		got := decodeBody[handler.TotalAPIResponse](t, rec)
		if got.Data.Total != 1200 {
			t.Errorf("Total = %d, want 1200", got.Data.Total)
		}
		if gotFilter.ServiceName == nil || *gotFilter.ServiceName != "Netflix" {
			t.Errorf("ServiceName filter = %v, want Netflix", gotFilter.ServiceName)
		}
	})

	t.Run("missing from/to", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/total", nil)
		rec := httptest.NewRecorder()

		h.Total(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("invalid date format", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/total?from=2025-01&to=12-2025", nil)
		rec := httptest.NewRecorder()

		h.Total(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("to before from", func(t *testing.T) {
		h := newTestHandler(&fakeRepo{})
		req := httptest.NewRequest(http.MethodGet, "/subscriptions/total?from=12-2025&to=01-2025", nil)
		rec := httptest.NewRecorder()

		h.Total(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}
