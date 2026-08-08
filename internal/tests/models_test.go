package tests

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Adioos/test-task-sb/internal/models"
)

func TestMonthYear_MarshalJSON(t *testing.T) {
	my := models.MonthYear(time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC))

	data, err := json.Marshal(my)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	const want = `"07-2025"`
	if string(data) != want {
		t.Errorf("Marshal() = %s, want %s", data, want)
	}
}

func TestMonthYear_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Time
		wantErr bool
	}{
		{
			name:  "valid month-year",
			input: `"07-2025"`,
			want:  time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "null",
			input: `null`,
			want:  time.Time{},
		},
		{
			name:  "empty string",
			input: `""`,
			want:  time.Time{},
		},
		{
			name:    "wrong format",
			input:   `"2025-07"`,
			wantErr: true,
		},
		{
			name:    "not a date",
			input:   `"garbage"`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var my models.MonthYear
			err := json.Unmarshal([]byte(tt.input), &my)

			if tt.wantErr {
				if err == nil {
					t.Fatal("Unmarshal() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}
			if !time.Time(my).Equal(tt.want) {
				t.Errorf("Unmarshal() = %v, want %v", time.Time(my), tt.want)
			}
		})
	}
}

func TestParseMonthYear(t *testing.T) {
	got, err := models.ParseMonthYear("01-2026")
	if err != nil {
		t.Fatalf("ParseMonthYear() error = %v", err)
	}
	want := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	if !time.Time(got).Equal(want) {
		t.Errorf("ParseMonthYear() = %v, want %v", time.Time(got), want)
	}

	if _, err := models.ParseMonthYear("13-2026"); err == nil {
		t.Error("ParseMonthYear() expected error for invalid month, got nil")
	}
}

func TestMonthYear_Scan(t *testing.T) {
	t.Run("valid time.Time", func(t *testing.T) {
		var my models.MonthYear
		in := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
		if err := my.Scan(in); err != nil {
			t.Fatalf("Scan() error = %v", err)
		}
		if !time.Time(my).Equal(in) {
			t.Errorf("Scan() = %v, want %v", time.Time(my), in)
		}
	})

	t.Run("nil", func(t *testing.T) {
		var my models.MonthYear
		if err := my.Scan(nil); err != nil {
			t.Fatalf("Scan() error = %v", err)
		}
		if !time.Time(my).IsZero() {
			t.Errorf("Scan(nil) = %v, want zero value", time.Time(my))
		}
	})

	t.Run("unsupported type", func(t *testing.T) {
		var my models.MonthYear
		if err := my.Scan("not-a-time"); err == nil {
			t.Error("Scan() expected error for unsupported type, got nil")
		}
	})
}

func TestMonthYear_String(t *testing.T) {
	my := models.MonthYear(time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC))
	if got, want := my.String(), "12-2025"; got != want {
		t.Errorf("String() = %s, want %s", got, want)
	}
}
