package invoice

import (
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
)

// ErrNotFound is what the repository answers for an id with no bill behind it.
//
// A value, not a message: FindByID used to return errors.New("invoice not found"),
// which nothing could compare against, so a typo in a bill id surfaced as a 500
// "could not record the invoice payment" with no log line (#3314).
var ErrNotFound = errors.New("invoice not found")

// Status represents the lifecycle stage of an invoice
type Status string

const (
	StatusOpen   Status = "OPEN"   // Current invoice, accepting transactions
	StatusClosed Status = "CLOSED" // Invoice closed, waiting payment
	StatusPaid   Status = "PAID"   // Invoice fully settled
	// StatusPartiallyPaid means money was paid against the bill but it is not
	// settled. Without it, a partial payment marked the bill PAID and the
	// remaining debt vanished from the ledger.
	StatusPartiallyPaid Status = "PARTIALLY_PAID"
	// StatusRefinanced means the bank cleared the outstanding balance and charged
	// it again as future instalments. The bill is settled and NO money was paid —
	// a distinction the ledger has to keep, because recording it as a payment
	// debits an account that nothing left.
	StatusRefinanced Status = "REFINANCED"
)

// paymentTolerance absorbs float dust so that instalments summing to the total
// within half a cent settle the bill instead of leaving it a fraction short.
const paymentTolerance = 0.005

// Invoice represents a credit card billing cycle
type Invoice struct {
	ID              string     `json:"id"`
	BankAccountID   string     `json:"bankAccountId"`   // Credit card account
	ReferenceDate   time.Time  `json:"referenceDate"`   // Month/Year reference (e.g., 2026-01-01 for January 2026)
	OpeningDate     time.Time  `json:"openingDate"`     // When this invoice started accepting transactions
	ClosingDate     time.Time  `json:"closingDate"`     // When this invoice closes
	DueDate         time.Time  `json:"dueDate"`         // Payment due date
	Amount          float64    `json:"amount"`          // Total invoice amount (confirmed + planned)
	ConfirmedAmount float64    `json:"confirmedAmount"` // Sum of CONFIRMED transactions only
	PlannedAmount   float64    `json:"plannedAmount"`   // Sum of PLANNED transactions only
	Status          Status     `json:"status"`
	PaidAt          *time.Time `json:"paidAt,omitempty"`
	PaidAmount      *float64   `json:"paidAmount,omitempty"`
	// RefinancedBy is the credit the bank posted when it converted this bill into
	// instalments. Naming the transaction is what lets the conversion be audited
	// later against the instalment plan it produced.
	RefinancedBy *string    `json:"refinancedBy,omitempty"`
	RefinancedAt *time.Time `json:"refinancedAt,omitempty"`
	// RefinancedAmount is what the bill owed at the moment of conversion. Recorded
	// rather than recomputed: Amount is restated whenever the cycle's lines change,
	// so anything derived from it drifts away from what the bank credited — and
	// this figure is what caps a single credit across more than one request.
	RefinancedAmount *float64  `json:"refinancedAmount,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// CreateParams contains the parameters to create a new invoice
type CreateParams struct {
	BankAccountID string
	ClosingDay    int
	DueDay        int
	ReferenceDate time.Time // The month this invoice refers to
}

// New creates a new invoice for a credit card billing cycle
func New(params CreateParams) (*Invoice, error) {
	if params.BankAccountID == "" {
		return nil, errors.New("bankAccountID is required")
	}
	if params.ClosingDay < 1 || params.ClosingDay > 31 {
		return nil, errors.New("closingDay must be between 1 and 31")
	}
	if params.DueDay < 1 || params.DueDay > 31 {
		return nil, errors.New("dueDay must be between 1 and 31")
	}
	if params.ReferenceDate.IsZero() {
		return nil, errors.New("referenceDate is required")
	}

	// Calculate opening, closing and due dates based on the reference month
	year := params.ReferenceDate.Year()
	month := params.ReferenceDate.Month()

	// Closing date is in the reference month
	closingDate := safeDate(year, month, params.ClosingDay)

	// Opening date is the day after previous closing (previous month's closing + 1)
	prevMonth := month - 1
	prevYear := year
	if prevMonth < 1 {
		prevMonth = 12
		prevYear--
	}
	prevClosingDate := safeDate(prevYear, prevMonth, params.ClosingDay)
	openingDate := prevClosingDate

	// Due date is typically in the same month as closing, but after closing
	// If dueDay <= closingDay, due date is in the next month
	var dueDate time.Time
	if params.DueDay > params.ClosingDay {
		dueDate = safeDate(year, month, params.DueDay)
	} else {
		nextMonth := month + 1
		nextYear := year
		if nextMonth > 12 {
			nextMonth = 1
			nextYear++
		}
		dueDate = safeDate(nextYear, nextMonth, params.DueDay)
	}

	now := time.Now()
	return &Invoice{
		ID:            uuid.New().String(),
		BankAccountID: params.BankAccountID,
		ReferenceDate: time.Date(year, month, 1, 0, 0, 0, 0, time.UTC),
		OpeningDate:   openingDate,
		ClosingDate:   closingDate,
		DueDate:       dueDate,
		Amount:        0,
		Status:        StatusOpen,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

// safeDate creates a date handling months with fewer days
func safeDate(year int, month time.Month, day int) time.Time {
	// Get the last day of the month
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstOfNextMonth.AddDate(0, 0, -1).Day()

	if day > lastDay {
		day = lastDay
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// Close closes the invoice for new transactions
func (i *Invoice) Close() error {
	if i.Status != StatusOpen {
		return errors.New("invoice is not open")
	}
	i.Status = StatusClosed
	i.touch()
	return nil
}

// Pay marks the invoice as paid
// Pay records a payment against the bill. Payments ACCUMULATE: the bill only
// becomes StatusPaid once they cover Amount, and stays StatusPartiallyPaid until
// then, so the outstanding debt remains visible.
//
// This matters in a cash squeeze, when a card bill is deliberately paid in parts.
// Settling it on the first payment regardless of size erased real debt from the
// ledger — the books looked right and were wrong.
func (i *Invoice) Pay(paidAmount float64, paidAt time.Time) error {
	if i.Status == StatusPaid {
		return errors.New("invoice is already paid")
	}
	// A converted bill is settled and nobody owes it. Paying it writes a real
	// debit for debt the bank already cleared, and leaves the row unrecoverable:
	// PAID with the conversion record still on it, which release refuses (not
	// REFINANCED) and Reopen refuses (not CLOSED). Release it first.
	if i.Status == StatusRefinanced {
		return errors.New("this bill was settled by a debt conversion; release it before paying")
	}
	if paidAmount <= 0 {
		return errors.New("paid amount must be greater than zero")
	}

	total := paidAmount
	if i.PaidAmount != nil {
		total += *i.PaidAmount
	}

	if total+paymentTolerance >= i.Amount {
		i.Status = StatusPaid
	} else {
		i.Status = StatusPartiallyPaid
	}

	i.PaidAmount = &total
	i.PaidAt = &paidAt
	i.touch()
	return nil
}

// Refinance settles the bill by debt conversion: the bank credits what is still
// owed and charges the same money again as instalments on later cycles.
//
// It deliberately leaves PaidAmount and PaidAt alone. A partial payment that
// really happened stays in the record, and the part nobody paid is not dressed
// up as having been paid — the instalments carry it, and they are transactions
// of their own.
func (i *Invoice) Refinance(transactionID string, at time.Time) error {
	if transactionID == "" {
		return errors.New("refinancing requires the transaction that converted the debt")
	}
	if i.Status == StatusOpen {
		return errors.New("an open cycle is still collecting charges and has no balance to convert")
	}
	if i.Status == StatusRefinanced {
		return errors.New("invoice is already refinanced")
	}
	if i.AmountRemaining() == 0 {
		return errors.New("invoice owes nothing to convert")
	}

	converted := i.AmountRemaining()
	i.Status = StatusRefinanced
	i.RefinancedBy = &transactionID
	i.RefinancedAt = &at
	i.RefinancedAmount = &converted
	i.touch()
	return nil
}

// ReleaseRefinancing undoes a conversion, putting the debt back where it was.
//
// Marking one is a human judgement and judgements are sometimes wrong; a credit
// can also be reversed after the fact. Without a way back the bill stays settled
// forever — re-running the conversion sees it already named by that credit and
// does nothing, another credit is refused, and Reopen refuses a converted bill.
//
// The status it returns to is derived rather than remembered: a bill paid in cash
// before being converted goes back to PARTIALLY_PAID, because that payment really
// happened and is still recorded.
func (i *Invoice) ReleaseRefinancing() error {
	if i.Status != StatusRefinanced {
		return errors.New("this bill was not settled by a debt conversion")
	}
	i.RefinancedBy = nil
	i.RefinancedAt = nil
	i.RefinancedAmount = nil
	i.Status = StatusClosed
	i.RederiveStatus()
	i.touch()
	return nil
}

// UnconvertedDrift is what a converted bill has been billed BEYOND what the
// conversion and any cash payment settled. It should be zero; anything else means
// charges landed on the cycle after it was converted — a back-dated purchase
// attaches to a closed cycle, since the lookup by date has no status filter.
//
// It is reported rather than owed on purpose. Turning it into AmountRemaining
// would create debt that Pay refuses and the screen refuses, with no route to
// settle it; surfacing it as drift sends it to a person, who can release the bill
// and handle it properly.
func (i *Invoice) UnconvertedDrift() float64 {
	return i.UnconvertedDriftAgainst(i.Amount)
}

// UnconvertedDriftAgainst is the same measure against a total supplied by the
// caller, normally the sum of the bill's live lines.
//
// It takes the HIGHER of the two. The stored total is deliberately not refreshed
// for a settled bill — reattaching an orphan line skips the recalculation so a
// statement figure is never overwritten — so a charge that lands afterwards can
// show up in the lines while `Amount` still reads the pre-charge figure. Measuring
// against the stored one alone reported zero drift for the very event this exists
// to catch, and the invariants check then excused the bill as frozen.
func (i *Invoice) UnconvertedDriftAgainst(billed float64) float64 {
	if i.Status != StatusRefinanced {
		return 0
	}
	settled := 0.0
	if i.RefinancedAmount != nil {
		settled = *i.RefinancedAmount
	}
	if i.PaidAmount != nil {
		settled += *i.PaidAmount
	}
	total := i.Amount
	if billed > total {
		total = billed
	}
	if drift := total - settled; drift > paymentTolerance {
		return drift
	}
	return 0
}

// IsSettled reports whether the bill still owes anything, by payment or by
// conversion. Consumers asking "is this debt" want this, not a status compare
// that silently misses whichever settlement kind was added last.
func (i *Invoice) IsSettled() bool {
	return i.Status == StatusPaid || i.Status == StatusRefinanced
}

// MarshalJSON adds the outstanding debt to the payload. It is DERIVED on every
// read rather than stored, so it can never drift from Amount and PaidAmount the
// way a persisted copy would.
func (i *Invoice) MarshalJSON() ([]byte, error) {
	type invoiceJSON Invoice
	return json.Marshal(struct {
		*invoiceJSON
		AmountRemaining float64 `json:"amountRemaining"`
	}{
		invoiceJSON:     (*invoiceJSON)(i),
		AmountRemaining: i.AmountRemaining(),
	})
}

// AmountRemaining is the debt still owed on this bill. It never goes negative:
// overpaying settles the bill, it does not create negative debt.
func (i *Invoice) AmountRemaining() float64 {
	if i.Status == StatusRefinanced {
		// A converted bill is settled and owes nothing. The balance moved to the
		// instalments, which are transactions of their own.
		//
		// Reporting debt here instead would be debt with no way to settle it: Pay
		// refuses a converted bill, and so does the screen. A charge that lands on
		// a converted cycle afterwards is real and must be seen — but as DRIFT, for
		// a person to release the bill and deal with it, which is what
		// UnconvertedDrift and the invariants check are for. Debt nobody can pay is
		// worse than debt nobody can see.
		return 0
	}
	paid := 0.0
	if i.PaidAmount != nil {
		paid = *i.PaidAmount
	} else if i.Status == StatusPaid {
		// Settled before amounts were recorded: the status is the only evidence
		// there is. Without this branch a legacy PAID row reports its whole value as
		// still owed, and since consumers prefer this derived field over their own
		// fallback, every historically paid bill would come back as debt.
		paid = i.Amount
	}
	remaining := i.Amount - paid
	if remaining < paymentTolerance {
		return 0
	}
	return remaining
}

// IsPartiallyPaid reports whether money was paid against the bill without
// settling it.
func (i *Invoice) IsPartiallyPaid() bool {
	return i.Status == StatusPartiallyPaid
}

// Reopen reopens a closed invoice (not paid)
func (i *Invoice) Reopen() error {
	if i.Status != StatusClosed {
		return errors.New("can only reopen closed invoices")
	}
	// A bill that was ever paid must not reopen, even after its payment is reversed.
	// RederiveStatus sends such a bill to CLOSED, which used to be unreachable from
	// PAID — so without this guard the path PAID -> reverse payment -> CLOSED ->
	// Reopen() puts an old cycle back to OPEN, and it starts accepting charges from a
	// later one. That is the merged-cycle failure, through a door opened by the fix
	// for something else.
	if i.PaidAt != nil || (i.PaidAmount != nil && *i.PaidAmount > 0) {
		return errors.New("a bill that was paid cannot be reopened; correct its transactions instead")
	}
	if i.RefinancedBy != nil {
		return errors.New("a bill converted into instalments cannot be reopened; correct its transactions instead")
	}
	i.Status = StatusOpen
	i.touch()
	return nil
}

// IsOpen returns true if the invoice is open for transactions
func (i *Invoice) IsOpen() bool {
	return i.Status == StatusOpen
}

// IsClosed returns true if the invoice is closed
func (i *Invoice) IsClosed() bool {
	return i.Status == StatusClosed
}

// IsPaid returns true if the invoice is paid
func (i *Invoice) IsPaid() bool {
	return i.Status == StatusPaid
}

// ContainsDate checks if a transaction date falls within this invoice's billing cycle
func (i *Invoice) ContainsDate(txDate time.Time) bool {
	// Normalize to date only (ignore time)
	txDateOnly := time.Date(txDate.Year(), txDate.Month(), txDate.Day(), 0, 0, 0, 0, time.UTC)
	openingOnly := time.Date(i.OpeningDate.Year(), i.OpeningDate.Month(), i.OpeningDate.Day(), 0, 0, 0, 0, time.UTC)
	closingOnly := time.Date(i.ClosingDate.Year(), i.ClosingDate.Month(), i.ClosingDate.Day(), 0, 0, 0, 0, time.UTC)

	return (txDateOnly.Equal(openingOnly) || txDateOnly.After(openingOnly)) &&
		txDateOnly.Before(closingOnly)
}

// GetReferenceName returns a human-readable name for the invoice (e.g., "Janeiro 2026")
func (i *Invoice) GetReferenceName() string {
	months := []string{
		"Janeiro", "Fevereiro", "Março", "Abril", "Maio", "Junho",
		"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro",
	}
	return months[i.ReferenceDate.Month()-1] + " " + string(rune('0'+i.ReferenceDate.Year()/1000)) +
		string(rune('0'+(i.ReferenceDate.Year()%1000)/100)) +
		string(rune('0'+(i.ReferenceDate.Year()%100)/10)) +
		string(rune('0'+i.ReferenceDate.Year()%10))
}

func (i *Invoice) touch() {
	i.UpdatedAt = time.Now()
}

// Repository defines the interface for invoice persistence
type Repository interface {
	Create(invoice *Invoice) error
	FindByID(id string) (*Invoice, error)
	FindByBankAccountID(bankAccountID string) ([]*Invoice, error)
	FindOpenByBankAccountID(bankAccountID string) (*Invoice, error)
	FindByBankAccountAndDate(bankAccountID string, txDate time.Time) (*Invoice, error)
	Update(invoice *Invoice) error
	Delete(id string) error
	FindOpenPastClosingDate(now time.Time) ([]*Invoice, error)
	// FindByRefinancedBy returns every bill a given credit has already converted.
	// Without it the cap can only see the bills named in the request at hand, and
	// one credit settles unlimited debt by being spent a few bills at a time.
	FindByRefinancedBy(transactionID string) ([]*Invoice, error)
}

// RestatePayments sets what a bill has been paid to what its live payment entries
// actually add up to, and re-derives the status from there.
//
// Pay() accumulates, which is right when money moves and wrong afterwards: reversing
// a payment left paid_amount standing, so a bill that had just been un-paid still read
// as PAID, still counted against the card limit, and — with the guard on Reopen — could
// not be recovered through the API at all. Payment is a derived fact like the total;
// this is the method that says so.
func (i *Invoice) RestatePayments(total float64) {
	if i == nil {
		return
	}
	if total <= 0 {
		i.PaidAmount = nil
		// PaidAt deliberately survives. It records that this bill was settled once,
		// and Reopen() reads it: clearing it here re-opened the path
		// PAID -> reverse the payment -> CLOSED -> Reopen() -> OPEN, which puts an old
		// cycle back to accepting charges from a later one. The bill is payable again
		// either way, because Pay() does not care about status — so nothing is lost by
		// keeping the fact.
	} else {
		restated := math.Round(total*100) / 100
		i.PaidAmount = &restated
	}
	i.RederiveStatus()
	i.touch()
}

// RederiveStatus recomputes the status from Amount and PaidAmount as they already
// stand. It records no payment and never touches PaidAmount.
//
// This is what a recalculation needs. Routing it through Pay() — which accumulates —
// doubled the recorded payment on every reversal, since a reversal recomputes the
// invoice immediately afterwards.
//
// It moves in both directions on purpose: a bill whose total drops below what was
// paid is settled, and a settled bill that later receives a charge owes again.
func (i *Invoice) RederiveStatus() {
	if i == nil || i.Status == StatusOpen {
		return
	}
	// A converted bill is settled by something this function cannot see. It runs
	// off PaidAmount alone, so the real case — 3.292,96 billed, 3.200,00 paid in
	// cash, the remaining 92,96 converted — lands in the partial branch and brings
	// the 92,96 back as debt. RefreshTotal calls this on the next charge, edit,
	// confirm or delete touching the cycle, so the settlement would last minutes.
	if i.Status == StatusRefinanced {
		return
	}
	paid := 0.0
	if i.PaidAmount != nil {
		paid = *i.PaidAmount
	}
	switch {
	case paid <= 0:
		if i.Status == StatusPaid || i.Status == StatusPartiallyPaid {
			i.Status = StatusClosed
		}
	case paid+paymentTolerance >= i.Amount:
		i.Status = StatusPaid
	default:
		i.Status = StatusPartiallyPaid
	}
	i.touch()
}
