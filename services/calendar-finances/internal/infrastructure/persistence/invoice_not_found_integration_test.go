//go:build integration
// +build integration

package persistence

import (
	"errors"
	"testing"

	"github.com/brunovieira/calendar-finances/internal/domain/invoice"
)

// #3314: FindByID answered a missing row with errors.New("invoice not found"), a value
// nobody could compare against, so every caller reported a typo in the id as the
// service being broken. The fakes returned their own text, which is why no unit test
// could see it -- this one runs against Postgres.
func TestInvoiceRepository_FindByID_MissingRowIsTheDomainSentinel(t *testing.T) {
	db := invoiceSumDB(t)
	_, err := NewInvoiceRepository(db).FindByID("4b2c0000-0000-4000-8000-0000000000ff")
	if !errors.Is(err, invoice.ErrNotFound) {
		t.Fatalf("got %v, want invoice.ErrNotFound", err)
	}
}
