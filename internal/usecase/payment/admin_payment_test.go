package payment

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

func approxEq(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

// 2026-01-05 is a Monday.
var trendStart = time.Date(2026, 1, 5, 9, 30, 0, 0, time.UTC)

func TestBucketPaymentsByPeriodDaily(t *testing.T) {
	payments := []entity.Payment{
		{CreatedAt: trendStart, Amount: 100, Status: entity.PaymentVerified},
		{CreatedAt: trendStart.Add(3 * time.Hour), Amount: 50, Status: entity.PaymentFailed},
		{CreatedAt: trendStart.Add(24 * time.Hour), Amount: 200, Status: entity.PaymentVerified},
	}
	trends := bucketPaymentsByPeriod(payments, "daily")
	if len(trends.Data) != 2 {
		t.Fatalf("daily: want 2 buckets got %d", len(trends.Data))
	}
	first, second := trends.Data[0], trends.Data[1]
	if first.TotalPayments != 2 || !approxEq(first.TotalAmount, 150) || !approxEq(first.SuccessRate, 50) {
		t.Fatalf("daily bucket1: %+v", first)
	}
	// Only one subsequent bucket: growth is vs. the previous (first) bucket.
	if second.TotalPayments != 1 || !approxEq(second.SuccessRate, 100) {
		t.Fatalf("daily bucket2: %+v", second)
	}
	if !approxEq(trends.Summary.AverageAmount, 350.0/3.0) {
		t.Fatalf("daily avg: %v", trends.Summary.AverageAmount)
	}
	if !approxEq(trends.Summary.TotalGrowth, -50) {
		t.Fatalf("daily total growth: %v", trends.Summary.TotalGrowth)
	}
	if !approxEq(trends.Summary.AmountGrowth, 50.0/150.0*100) {
		t.Fatalf("daily amount growth: %v", trends.Summary.AmountGrowth)
	}
}

func TestBucketPaymentsByPeriodWeekly(t *testing.T) {
	// Monday 2026-01-05 and Sunday 2026-01-11 share a Monday-start week;
	// Monday 2026-01-12 starts the next.
	payments := []entity.Payment{
		{CreatedAt: trendStart, Amount: 10, Status: entity.PaymentPending},
		{CreatedAt: time.Date(2026, 1, 11, 23, 0, 0, 0, time.UTC), Amount: 20, Status: entity.PaymentPending},
		{CreatedAt: time.Date(2026, 1, 12, 0, 30, 0, 0, time.UTC), Amount: 30, Status: entity.PaymentVerified},
	}
	trends := bucketPaymentsByPeriod(payments, "weekly")
	if len(trends.Data) != 2 {
		t.Fatalf("weekly: want 2 buckets got %d", len(trends.Data))
	}
	wantFirst := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	wantSecond := time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC)
	if !trends.Data[0].Date.Equal(wantFirst) || !trends.Data[1].Date.Equal(wantSecond) {
		t.Fatalf("weekly dates: %v %v", trends.Data[0].Date, trends.Data[1].Date)
	}
	if trends.Data[0].TotalPayments != 2 || trends.Data[1].TotalPayments != 1 {
		t.Fatalf("weekly counts: %+v", trends.Data)
	}
	if !approxEq(trends.Data[0].SuccessRate, 0) || !approxEq(trends.Data[1].SuccessRate, 100) {
		t.Fatalf("weekly rates: %+v", trends.Data)
	}
}

func TestBucketPaymentsByPeriodMonthly(t *testing.T) {
	payments := []entity.Payment{
		{CreatedAt: time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC), Amount: 100, Status: entity.PaymentVerified},
		{CreatedAt: time.Date(2026, 2, 2, 12, 0, 0, 0, time.UTC), Amount: 300, Status: entity.PaymentVerified},
		{CreatedAt: time.Date(2026, 2, 28, 12, 0, 0, 0, time.UTC), Amount: 100, Status: entity.PaymentPending},
	}
	trends := bucketPaymentsByPeriod(payments, "monthly")
	if len(trends.Data) != 2 {
		t.Fatalf("monthly: want 2 buckets got %d", len(trends.Data))
	}
	if !trends.Data[0].Date.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("monthly date0: %v", trends.Data[0].Date)
	}
	if !trends.Data[1].Date.Equal(time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("monthly date1: %v", trends.Data[1].Date)
	}
	if trends.Data[1].TotalPayments != 2 || !approxEq(trends.Data[1].SuccessRate, 50) {
		t.Fatalf("monthly bucket2: %+v", trends.Data[1])
	}
	if !approxEq(trends.Summary.AmountGrowth, 300) {
		t.Fatalf("monthly amount growth: %v", trends.Summary.AmountGrowth)
	}
}

func TestBucketPaymentsByPeriodEmpty(t *testing.T) {
	trends := bucketPaymentsByPeriod(nil, "daily")
	if len(trends.Data) != 0 {
		t.Fatalf("empty: want 0 got %d", len(trends.Data))
	}
	if trends.Summary.TotalGrowth != 0 || trends.Summary.AmountGrowth != 0 || trends.Summary.AverageAmount != 0 {
		t.Fatalf("empty summary: %+v", trends.Summary)
	}
}

func TestValidateTrendPeriod(t *testing.T) {
	for _, period := range []string{"daily", "weekly", "monthly"} {
		if err := validateTrendPeriod(period); err != nil {
			t.Fatalf("%s: %v", period, err)
		}
	}
	if err := validateTrendPeriod("hourly"); err == nil {
		t.Fatalf("want error for hourly")
	}
}

func TestRenderPaymentsCSV(t *testing.T) {
	paymentDate := time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)
	payments := []entity.Payment{
		{
			ID: 1, BookingID: 2, TenantID: 3, InvoiceID: 4, Amount: 100.5,
			Status: entity.PaymentVerified, PaymentMethod: entity.PaymentMethodManual,
			PaymentChannel: "bca", TransactionID: "TX-1",
			PaymentDate: &paymentDate, CreatedAt: trendStart, UpdatedAt: trendStart,
		},
	}
	out, err := renderPaymentsCSV(payments)
	if err != nil {
		t.Fatalf("csv: %v", err)
	}
	text := string(out)
	if !strings.HasPrefix(text, strings.Join(csvHeader, ",")+"\n") {
		t.Fatalf("csv header: %q", text)
	}
	if !strings.Contains(text, "1,2,3,4,100.50,verified,manual,bca,TX-1,") {
		t.Fatalf("csv row: %q", text)
	}
	// Empty list renders just the header.
	empty, err := renderPaymentsCSV(nil)
	if err != nil {
		t.Fatalf("csv empty: %v", err)
	}
	if strings.Count(string(empty), "\n") != 1 {
		t.Fatalf("csv empty lines: %q", string(empty))
	}
}

func TestRenderPaymentsJSON(t *testing.T) {
	payments := []entity.Payment{{ID: 1, Amount: 100, Status: entity.PaymentVerified, CreatedAt: trendStart, UpdatedAt: trendStart}}
	out, err := renderPaymentsJSON(payments)
	if err != nil {
		t.Fatalf("json: %v", err)
	}
	if !strings.Contains(string(out), `"payment_id": 1`) {
		t.Fatalf("json body: %s", string(out))
	}
	// Nil renders as an empty array, not null.
	empty, err := renderPaymentsJSON(nil)
	if err != nil {
		t.Fatalf("json empty: %v", err)
	}
	if string(empty) != "[]" {
		t.Fatalf("json empty: %s", string(empty))
	}
}

func TestNewReportID(t *testing.T) {
	id := newReportID("monthly summary")
	if !strings.HasPrefix(id, "monthly_summary-") {
		t.Fatalf("report id prefix: %q", id)
	}
	if len(id) != len("monthly_summary-")+36 { // UUID string length
		t.Fatalf("report id length: %q (%d)", id, len(id))
	}
	if newReportID("monthly summary") == id {
		t.Fatalf("report ids must be unique")
	}
	// Empty type falls back to "payment".
	fallback := newReportID("")
	if !strings.HasPrefix(fallback, "payment-") {
		t.Fatalf("report id fallback: %q", fallback)
	}
}

func TestStatusValidators(t *testing.T) {
	for _, s := range []entity.PaymentStatus{entity.PaymentPending, entity.PaymentVerified, entity.PaymentFailed} {
		if !isValidPaymentStatus(s) {
			t.Fatalf("valid payment status rejected: %s", s)
		}
	}
	for _, s := range []entity.PaymentStatus{entity.PaymentRefunded, entity.PaymentExpired, "bogus"} {
		if isValidPaymentStatus(s) {
			t.Fatalf("invalid payment status accepted: %s", s)
		}
	}
	for _, s := range []entity.InvoiceStatus{entity.InvoiceUnpaid, entity.InvoicePartiallyPaid, entity.InvoicePaid} {
		if !isValidInvoiceStatus(s) {
			t.Fatalf("valid invoice status rejected: %s", s)
		}
	}
	if isValidInvoiceStatus("bogus") {
		t.Fatalf("invalid invoice status accepted")
	}
}
