package shared

import "testing"

func TestNewPaginationMeta(t *testing.T) {
	tests := []struct {
		name           string
		page           int
		limit          int
		total          int64
		wantPage       int
		wantLimit      int
		wantTotalPages int64
	}{
		{
			name:           "data kosong",
			page:           1,
			limit:          20,
			total:          0,
			wantPage:       1,
			wantLimit:      20,
			wantTotalPages: 0,
		},
		{
			name:           "total pas kelipatan limit",
			page:           1,
			limit:          10,
			total:          20,
			wantPage:       1,
			wantLimit:      10,
			wantTotalPages: 2,
		},
		{
			name:           "total ada sisa pembagian",
			page:           2,
			limit:          10,
			total:          21,
			wantPage:       2,
			wantLimit:      10,
			wantTotalPages: 3,
		},
		{
			name:           "page dan limit tidak valid pakai default",
			page:           0,
			limit:          -5,
			total:          25,
			wantPage:       1,
			wantLimit:      20,
			wantTotalPages: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NewPaginationMeta(tc.page, tc.limit, tc.total)
			if got.Page != tc.wantPage {
				t.Errorf("Page = %d, want %d", got.Page, tc.wantPage)
			}
			if got.Limit != tc.wantLimit {
				t.Errorf("Limit = %d, want %d", got.Limit, tc.wantLimit)
			}
			if got.TotalPages != tc.wantTotalPages {
				t.Errorf("TotalPages = %d, want %d", got.TotalPages, tc.wantTotalPages)
			}
		})
	}
}

func TestListQuery_Offset(t *testing.T) {
	q := ListQuery{Page: 3, Limit: 15}
	if got := q.Offset(); got != 30 {
		t.Errorf("Offset() = %d, want 30", got)
	}

	capped := ListQuery{Page: 2, Limit: 500}
	if got := capped.NormalizedLimit(); got != 100 {
		t.Errorf("NormalizedLimit() = %d, want 100", got)
	}
}

func TestNewListOutput_NilSliceBecomesEmpty(t *testing.T) {
	var nilItems []string
	out := NewListOutput(nilItems, PaginationMeta{Page: 1, Limit: 20})

	if out.Body.Data == nil {
		t.Fatal("expected non-nil empty slice for JSON [], got nil")
	}
	if len(out.Body.Data) != 0 {
		t.Errorf("expected length 0, got %d", len(out.Body.Data))
	}
}
