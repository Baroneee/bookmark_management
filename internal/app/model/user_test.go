package model

import (
	"testing"

	"github.com/google/uuid"
)

func TestUserBeforeCreateGeneratesID(t *testing.T) {
	user := &User{}
	if err := user.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate() error = %v", err)
	}
	if _, err := uuid.Parse(user.ID); err != nil {
		t.Fatalf("BeforeCreate() generated invalid UUID %q: %v", user.ID, err)
	}
}

func TestUserBeforeCreatePreservesExistingID(t *testing.T) {
	const existingID = "3d64662d-8498-4390-8cbf-9e34081980e7"
	user := &User{ID: existingID}
	if err := user.BeforeCreate(nil); err != nil {
		t.Fatalf("BeforeCreate() error = %v", err)
	}
	if user.ID != existingID {
		t.Errorf("BeforeCreate() changed existing ID to %q", user.ID)
	}
}
