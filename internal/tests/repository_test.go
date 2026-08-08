package tests

import (
	"testing"
	"time"

	"github.com/Adioos/test-task-sb/internal/repository"
)

func TestMonthsBetween(t *testing.T) {
	tests := []struct {
		name string
		a    time.Time
		b    time.Time
		want int
	}{
		{
			name: "same month",
			a:    time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			b:    time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			want: 0,
		},
		{
			name: "one month apart",
			a:    time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			b:    time.Date(2025, time.August, 1, 0, 0, 0, 0, time.UTC),
			want: 1,
		},
		{
			name: "spans a year boundary",
			a:    time.Date(2025, time.November, 1, 0, 0, 0, 0, time.UTC),
			b:    time.Date(2026, time.February, 1, 0, 0, 0, 0, time.UTC),
			want: 3,
		},
		{
			name: "multiple years",
			a:    time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC),
			b:    time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			want: 24,
		},
		{
			name: "b before a",
			a:    time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
			b:    time.Date(2025, time.June, 1, 0, 0, 0, 0, time.UTC),
			want: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := repository.MonthsBetween(tt.a, tt.b); got != tt.want {
				t.Errorf("MonthsBetween(%v, %v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
