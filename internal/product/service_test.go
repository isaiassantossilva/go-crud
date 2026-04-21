package product

import (
	"context"
	"errors"
	"testing"
	"time"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	s := NewService(NewMemoryRepository())
	s.now = func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	return s
}

func TestService_Create(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateInput
		wantErr error
	}{
		{"valid", CreateInput{Name: "Book", PriceCents: 1999, Stock: 10}, nil},
		{"empty name", CreateInput{Name: "   ", PriceCents: 10}, ErrInvalidInput},
		{"negative price", CreateInput{Name: "x", PriceCents: -1}, ErrInvalidInput},
		{"negative stock", CreateInput{Name: "x", PriceCents: 10, Stock: -3}, ErrInvalidInput},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestService(t)
			got, err := svc.Create(context.Background(), tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID == "" {
				t.Error("expected generated ID, got empty string")
			}
			if got.CreatedAt.IsZero() {
				t.Error("expected CreatedAt to be set")
			}
		})
	}
}

func TestService_Update_PartialPatch(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	p, err := svc.Create(ctx, CreateInput{Name: "old", PriceCents: 100, Stock: 5})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	newName := "new"
	updated, err := svc.Update(ctx, p.ID, UpdateInput{Name: &newName})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Name != "new" {
		t.Errorf("Name = %q, want %q", updated.Name, "new")
	}
	if updated.PriceCents != 100 {
		t.Errorf("PriceCents = %d, want unchanged value 100", updated.PriceCents)
	}
}

func TestService_Update_NotFound(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.Update(context.Background(), "missing", UpdateInput{})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestService_Delete(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()
	p, _ := svc.Create(ctx, CreateInput{Name: "x", PriceCents: 10})

	if err := svc.Delete(ctx, p.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Get(ctx, p.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete, err = %v, want ErrNotFound", err)
	}
}

func TestService_Get_EmptyID(t *testing.T) {
	_, err := newTestService(t).Get(context.Background(), "   ")
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("err = %v, want ErrInvalidInput", err)
	}
}
