package expense

import (
	"errors"
	"strings"
	"testing"
)

func TestDraftNormalize(t *testing.T) {
	t.Parallel()

	valid := Draft{AmountMinor: 1250, Category: "Кафе", SpentOn: "2026-12-28", Note: "обед"}

	tests := []struct {
		name    string
		change  func(*Draft)
		wantErr bool
	}{
		{"valid", func(*Draft) {}, false},
		{"trims spaces", func(d *Draft) { d.Category = "  Кафе "; d.Note = " обед\n" }, false},
		{"category limit counts characters", func(d *Draft) { d.Category = strings.Repeat("я", 51) }, true},
		{"zero amount", func(d *Draft) { d.AmountMinor = 0 }, true},
		{"negative amount", func(d *Draft) { d.AmountMinor = -1 }, true},
		{"amount too large", func(d *Draft) { d.AmountMinor = maxAmountMinor + 1 }, true},
		{"blank category", func(d *Draft) { d.Category = "  " }, true},
		{"impossible date", func(d *Draft) { d.SpentOn = "2026-02-30" }, true},
		{"note too long", func(d *Draft) { d.Note = strings.Repeat("я", 501) }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			draft := valid
			tt.change(&draft)
			got, err := draft.Normalize()

			if tt.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("error = %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != valid {
				t.Errorf("got %+v, want %+v", got, valid)
			}
		})
	}
}
