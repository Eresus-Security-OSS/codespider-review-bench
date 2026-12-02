package invoice_test

import (
	"testing"

	invoice "github.com/Eresus-Security-OSS/codespider-review-bench"
)

func TestTotal(t *testing.T) {
	if got := invoice.Total(1200); got != 1200 {
		t.Fatalf("Total(1200) = %d, want 1200", got)
	}
}
