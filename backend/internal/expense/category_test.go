package expense

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeCategoryName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{"trims spaces", "  Кафе ", "Кафе", nil},
		{"limit counts characters", strings.Repeat("я", 50), strings.Repeat("я", 50), nil},
		{"too long", strings.Repeat("я", 51), "", ErrInvalid},
		{"blank", " \t", "", ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := NormalizeCategoryName(tt.input)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("got %q, %v; want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
