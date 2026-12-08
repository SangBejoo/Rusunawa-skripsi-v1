package usecase

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/SangBejoo/Rusunawa/internal/entity"
)

func mustTime(s string) time.Time {
	t, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		panic(err)
	}
	return t
}

func timePtr(t time.Time) *time.Time { return &t }

func TestComputeIssueAnalytics(t *testing.T) {
	start := mustTime("2026-11-01 00:00:00")
	end := mustTime("2026-11-30 23:59:59")

	tests := []struct {
		name       string
		issues     []*entity.Issue
		wantTotal  int
		wantOpen   int
		wantProg   int
		wantRes    int
		wantClosed int
		wantAvg    float64
		wantCat    map[string]int
		wantPri    map[string]int
	}{
		{
			name:       "empty",
			issues:     nil,
			wantCat:    map[string]int{},
			wantPri:    map[string]int{},
		},
		{
			name: "mixed statuses with resolved times",
			issues: []*entity.Issue{
				{Status: "open", ReportedAt: mustTime("2026-11-10 10:00:00"), Category: "plumbing", Priority: "high"},
				{Status: "in_progress", ReportedAt: mustTime("2026-11-11 10:00:00"), Category: "electrical", Priority: "medium"},
				{Status: "resolved", ReportedAt: mustTime("2026-11-12 10:00:00"), ResolvedAt: timePtr(mustTime("2026-11-13 22:00:00")), Category: "plumbing", Priority: "low"}, // 36h
				{Status: "resolved", ReportedAt: mustTime("2026-11-13 10:00:00"), ResolvedAt: timePtr(mustTime("2026-11-14 10:00:00")), Category: "plumbing", Priority: "high"}, // 24h
				{Status: "closed", ReportedAt: mustTime("2026-11-15 10:00:00"), ResolvedAt: timePtr(mustTime("2026-11-20 10:00:00")), Category: "cleaning", Priority: "medium"}, // closed is not counted in avg
			},
			wantTotal:  5,
			wantOpen:   1,
			wantProg:   1,
			wantRes:    2,
			wantClosed: 1,
			wantAvg:    30,
			wantCat:    map[string]int{"plumbing": 3, "electrical": 1, "cleaning": 1},
			wantPri:    map[string]int{"high": 2, "medium": 2, "low": 1},
		},
		{
			name: "date range excludes outside + nil issue skipped",
			issues: []*entity.Issue{
				nil,
				{Status: "open", ReportedAt: mustTime("2026-10-31 23:59:59"), Category: "plumbing", Priority: "high"},
				{Status: "open", ReportedAt: mustTime("2026-11-01 00:00:00"), Category: "plumbing", Priority: "high"},
				{Status: "open", ReportedAt: mustTime("2026-11-30 23:59:59"), Category: "cleaning", Priority: "low"},
				{Status: "open", ReportedAt: mustTime("2026-12-01 00:00:00"), Category: "cleaning", Priority: "low"},
			},
			wantTotal: 2,
			wantOpen:  2,
			wantCat:   map[string]int{"plumbing": 1, "cleaning": 1},
			wantPri:   map[string]int{"high": 1, "low": 1},
		},
		{
			name: "resolved without resolvedAt ignored in avg",
			issues: []*entity.Issue{
				{Status: "resolved", ReportedAt: mustTime("2026-11-10 10:00:00"), Category: "plumbing", Priority: "high"},
				{Status: "resolved", ReportedAt: mustTime("2026-11-11 10:00:00"), ResolvedAt: timePtr(mustTime("2026-11-12 10:00:00")), Category: "plumbing", Priority: "high"}, // 24h
			},
			wantTotal: 2,
			wantRes:   2,
			wantAvg:   24,
			wantCat:   map[string]int{"plumbing": 2},
			wantPri:   map[string]int{"high": 2},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := computeIssueAnalytics(tc.issues, start, end)
			if got.TotalIssues != tc.wantTotal {
				t.Errorf("TotalIssues = %d, want %d", got.TotalIssues, tc.wantTotal)
			}
			if got.OpenIssues != tc.wantOpen {
				t.Errorf("OpenIssues = %d, want %d", got.OpenIssues, tc.wantOpen)
			}
			if got.InProgressIssues != tc.wantProg {
				t.Errorf("InProgressIssues = %d, want %d", got.InProgressIssues, tc.wantProg)
			}
			if got.ResolvedIssues != tc.wantRes {
				t.Errorf("ResolvedIssues = %d, want %d", got.ResolvedIssues, tc.wantRes)
			}
			if got.ClosedIssues != tc.wantClosed {
				t.Errorf("ClosedIssues = %d, want %d", got.ClosedIssues, tc.wantClosed)
			}
			if math.Abs(got.AvgResolutionTime-tc.wantAvg) > 1e-9 {
				t.Errorf("AvgResolutionTime = %v, want %v", got.AvgResolutionTime, tc.wantAvg)
			}
			if !reflect.DeepEqual(got.ByCategory, tc.wantCat) {
				t.Errorf("ByCategory = %v, want %v", got.ByCategory, tc.wantCat)
			}
			if !reflect.DeepEqual(got.ByPriority, tc.wantPri) {
				t.Errorf("ByPriority = %v, want %v", got.ByPriority, tc.wantPri)
			}
			if len(got.RecentTrends) != 7 {
				t.Errorf("RecentTrends len = %d, want 7", len(got.RecentTrends))
			}
		})
	}
}

func TestComputeIssueAnalyticsRecentTrends(t *testing.T) {
	start := mustTime("2026-11-01 00:00:00")
	end := mustTime("2026-11-30 12:00:00")

	issues := []*entity.Issue{
		{Status: "open", ReportedAt: mustTime("2026-11-24 08:00:00")},  // 6 days before -> idx 0
		{Status: "open", ReportedAt: mustTime("2026-11-24 18:00:00")},  // 6 days before -> idx 0
		{Status: "open", ReportedAt: mustTime("2026-11-30 09:00:00")},  // same day -> idx 6
		{Status: "open", ReportedAt: mustTime("2026-11-20 09:00:00")},  // outside 7d window -> not counted in trends
		{Status: "open", ReportedAt: mustTime("2026-11-27 09:00:00")},  // 3 days before -> idx 3
	}

	got := computeIssueAnalytics(issues, start, end)

	want := []entity.IssueTrend{
		{Date: "2026-11-24", Count: 2},
		{Date: "2026-11-25", Count: 0},
		{Date: "2026-11-26", Count: 0},
		{Date: "2026-11-27", Count: 1},
		{Date: "2026-11-28", Count: 0},
		{Date: "2026-11-29", Count: 0},
		{Date: "2026-11-30", Count: 1},
	}
	if !reflect.DeepEqual(got.RecentTrends, want) {
		t.Errorf("RecentTrends = %+v, want %+v", got.RecentTrends, want)
	}
	// Total still counts the issue outside the 7-day trend window.
	if got.TotalIssues != 5 {
		t.Errorf("TotalIssues = %d, want 5", got.TotalIssues)
	}
}
