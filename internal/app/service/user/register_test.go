package user

import (
	"context"
	"errors"
	"testing"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	"github.com/Baroneee/EBVN_Assignment_1/pkg/utils"
)

type userRepositoryStub struct {
	created *model.User
	err     error
}

func (r *userRepositoryStub) CreateUser(_ context.Context, user *model.User) error {
	r.created = user
	return r.err
}

func TestRegisterCreatesUserWithHashedPassword(t *testing.T) {
	repo := &userRepositoryStub{}
	svc := NewService(repo)

	created, err := svc.Register(t.Context(), "Test User", "testuser", "password123", "test@example.com")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if created != repo.created {
		t.Fatal("Register() returned a different user than the repository received")
	}
	if created.DisplayName != "Test User" || created.Username != "testuser" || created.Email != "test@example.com" {
		t.Errorf("Register() returned unexpected user fields: %+v", created)
	}
	if created.Password == "password123" || !utils.CompareHashWithString(created.Password, "password123") {
		t.Error("Register() did not hash the password correctly")
	}
}

func TestRegisterReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	repo := &userRepositoryStub{err: wantErr}
	svc := NewService(repo)

	created, err := svc.Register(t.Context(), "Test User", "testuser", "password123", "test@example.com")
	if !errors.Is(err, wantErr) {
		t.Fatalf("Register() error = %v, want %v", err, wantErr)
	}
	if created == nil {
		t.Fatal("Register() should return the constructed user with the repository error")
	}
}
