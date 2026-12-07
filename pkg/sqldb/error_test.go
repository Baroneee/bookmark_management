package sqldb

import (
	"errors"
	"testing"
)

func TestCatchDBErr(t *testing.T) {
	originalErr := errors.New("database error")
	mappedErr := errors.New("duplicate value")

	t.Run("maps matching error", func(t *testing.T) {
		got := CatchDBErr([]Filter{
			func(err error) (bool, error) {
				return errors.Is(err, originalErr), mappedErr
			},
		}, originalErr)
		if !errors.Is(got, mappedErr) {
			t.Fatalf("CatchDBErr() = %v, want %v", got, mappedErr)
		}
	})

	t.Run("returns original error when unmatched", func(t *testing.T) {
		got := CatchDBErr([]Filter{
			func(error) (bool, error) { return false, mappedErr },
		}, originalErr)
		if !errors.Is(got, originalErr) {
			t.Fatalf("CatchDBErr() = %v, want original error %v", got, originalErr)
		}
	})

	t.Run("stops at first matching filter", func(t *testing.T) {
		secondFilterCalled := false
		got := CatchDBErr([]Filter{
			func(error) (bool, error) { return true, mappedErr },
			func(error) (bool, error) {
				secondFilterCalled = true
				return true, originalErr
			},
		}, originalErr)
		if !errors.Is(got, mappedErr) {
			t.Fatalf("CatchDBErr() = %v, want first mapped error %v", got, mappedErr)
		}
		if secondFilterCalled {
			t.Error("CatchDBErr() called a filter after the first match")
		}
	})
}
