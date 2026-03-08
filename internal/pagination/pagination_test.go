package pagination

import (
	"testing"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

func TestApplyPaginationBounds(t *testing.T) {
	items := make([]int, 0)
	for i := 0; i < 55; i++ {
		items = append(items, i)
	}

	// page 1, default page size 20 -> items 0..19
	paged, meta := Apply(items, 1, 20)
	if len(paged) != 20 {
		t.Fatalf("expected 20 items, got %d", len(paged))
	}
	if meta.Total != 55 {
		t.Fatalf("expected total 55, got %d", meta.Total)
	}

	// page beyond end should return empty slice
	paged, meta = Apply(items, 10, 10)
	if len(paged) != 0 {
		t.Fatalf("expected 0 items for out-of-range page, got %d", len(paged))
	}
	if meta.Page != 10 {
		t.Fatalf("expected page 10, got %d", meta.Page)
	}

	// pageSize > max should be capped
	_, meta = Apply(items, 1, 1000)
	if meta.PageSize != 100 {
		t.Fatalf("expected pageSize capped to 100, got %d", meta.PageSize)
	}

	// zero/negative page/pageSize should normalize
	_, meta = Apply(items, 0, 0)
	if meta.Page != 1 || meta.PageSize != 20 {
		t.Fatalf("expected normalized page=1,pageSize=20 got page=%d,pageSize=%d", meta.Page, meta.PageSize)
	}

	// works with generic types (ensure compile-time generics support)
	_, _ = Apply([]model.Pagination{}, 1, 10)
}
