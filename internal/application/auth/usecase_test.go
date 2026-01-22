package auth

import (
	"context"
	"testing"

	"gitlab.mk-dev.ru/service/cpg-service/internal/config"
)

func TestAuthInit_ReturnsResponseAndNoError(t *testing.T) {
	uc := NewUseCases(&config.Repositories{})
	resp, err := uc.AuthInit(context.Background(), nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil {
		t.Fatalf("expected non-nil response")
	}
}

func TestAuthToken_ReturnsResponseAndNoError(t *testing.T) {
	uc := NewUseCases(&config.Repositories{})
	resp, err := uc.AuthToken(context.Background(), nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil {
		t.Fatalf("expected non-nil response")
	}
}

func TestUserInfo_ReturnsResponseAndNoError(t *testing.T) {
	uc := NewUseCases(&config.Repositories{})
	resp, err := uc.UserInfo(context.Background(), nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp == nil {
		t.Fatalf("expected non-nil response")
	}
}
