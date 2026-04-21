package product

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryRepository_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()

	want := Product{ID: "abc", Name: "book", PriceCents: 1999, CreatedAt: time.Now()}
	if err := repo.Create(ctx, want); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := repo.GetByID(ctx, "abc")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != want.Name {
		t.Errorf("Name = %q, want %q", got.Name, want.Name)
	}
}

func TestMemoryRepository_CreateDuplicate(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	p := Product{ID: "abc"}

	if err := repo.Create(ctx, p); err != nil {
		t.Fatalf("first create: %v", err)
	}
	if err := repo.Create(ctx, p); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("err = %v, want ErrAlreadyExists", err)
	}
}

func TestMemoryRepository_GetNotFound(t *testing.T) {
	_, err := NewMemoryRepository().GetByID(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemoryRepository_Update(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	_ = repo.Create(ctx, Product{ID: "x", Name: "old"})

	if err := repo.Update(ctx, Product{ID: "x", Name: "new"}); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, _ := repo.GetByID(ctx, "x")
	if got.Name != "new" {
		t.Errorf("Name = %q, want %q", got.Name, "new")
	}
}

func TestMemoryRepository_UpdateNotFound(t *testing.T) {
	err := NewMemoryRepository().Update(context.Background(), Product{ID: "missing"})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestMemoryRepository_Delete(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	_ = repo.Create(ctx, Product{ID: "x"})

	if err := repo.Delete(ctx, "x"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("after delete, err = %v, want ErrNotFound", err)
	}
}

func TestMemoryRepository_ListOrderedByCreatedAt(t *testing.T) {
	ctx := context.Background()
	repo := NewMemoryRepository()
	now := time.Now()
	_ = repo.Create(ctx, Product{ID: "1", CreatedAt: now.Add(2 * time.Second)})
	_ = repo.Create(ctx, Product{ID: "2", CreatedAt: now.Add(1 * time.Second)})

	list, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("len = %d, want 2", len(list))
	}
	if list[0].ID != "2" {
		t.Errorf("list[0].ID = %q, want %q", list[0].ID, "2")
	}
}
