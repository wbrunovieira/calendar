package usecases

import (
	"errors"

	"github.com/brunovieira/calendar-finances/internal/domain/bankaccount"
	"github.com/brunovieira/calendar-finances/internal/domain/invoice"
)

var (
	ErrProfileAlreadyExists   = errors.New("profile already exists for this calendar")
	ErrProfileNotFound        = errors.New("profile not found")
	ErrInvalidInput           = errors.New("invalid input")
	ErrCategoryNotFound       = errors.New("category not found")
	ErrCostCenterNotFound     = errors.New("cost center not found")
	ErrTransactionNotFound    = errors.New("transaction not found")
	ErrBankAccountMismatch    = errors.New("bank account does not belong to profile")
	ErrDestinationRequired    = errors.New("destination account is required for transfer")
	ErrInvalidTransactionType = errors.New("invalid transaction type")
	ErrInsufficientBalance    = errors.New("insufficient balance to complete transaction")
	ErrCreditLimitExceeded    = errors.New("credit limit exceeded for this transaction")
	ErrRecurringNotFound      = errors.New("recurring transaction not found")
	ErrBudgetTargetNotFound   = errors.New("budget target not found")
	// The domain's value, not a copy of its text: the repository returns this one, so
	// a handler comparing against it now recognises a missing account instead of
	// reporting the service broken.
	ErrBankAccountNotFound = bankaccount.ErrNotFound
	// Same reasoning, for bills (#3314).
	ErrInvoiceNotFound             = invoice.ErrNotFound
	ErrInvoiceNotOpen              = errors.New("invoice is not open")
	ErrInvoiceAlreadyPaid          = errors.New("invoice is already paid")
	ErrNotCreditCard               = errors.New("bank account is not a credit card")
	ErrDestinationCategoryRequired = errors.New("destination category is required for cross-profile transfer")
	ErrGoalNotFound                = errors.New("goal not found")
	ErrCapitalContributionNotFound = errors.New("capital contribution not found")
	ErrCompanyAssetNotFound        = errors.New("company asset not found")
	ErrMarketingCampaignNotFound   = errors.New("marketing campaign not found")
	ErrInvalidCurrency             = errors.New("invalid currency: must be BRL, USD, or EUR")
	ErrPositionHasNoQuotas         = errors.New("account has no quotas to sell")
	ErrCannotSellMoreThanHeld      = errors.New("cannot sell more quotas than held")
	ErrAccountNotLinked            = errors.New("investment account is not linked to a cash account")
	// An account holds one currency, and Wise is modelled as three accounts for
	// exactly that reason. A row in another currency makes every total and every
	// reconciliation on that account wrong by the exchange rate, invisibly.
	ErrCurrencyMismatch = errors.New("the transaction currency must match the account currency")
)
