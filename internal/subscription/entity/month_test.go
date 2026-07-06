package entity_test

import (
	"testing"
	"time"

	"effective-test/internal/subscription/entity"
)

const testYear = 2025

func TestParseMonth(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    time.Time
		wantErr bool
	}{
		{
			name:    "valid month",
			raw:     "07-2025",
			want:    time.Date(testYear, time.July, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name:    "month without leading zero",
			raw:     "7-2025",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "month greater than twelve",
			raw:     "13-2025",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "zero month",
			raw:     "00-2025",
			want:    time.Time{},
			wantErr: true,
		},
		{
			name:    "short year",
			raw:     "07-25",
			want:    time.Time{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := entity.ParseMonth(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseMonth() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && !got.Time().Equal(tt.want) {
				t.Fatalf("ParseMonth() = %s, want %s", got.Time(), tt.want)
			}
		})
	}
}
