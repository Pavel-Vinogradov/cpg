package config

import "testing"

func TestPostgresService_Health_DBNil_ReturnsError(t *testing.T) {
	s := &PostgresService{}
	if err := s.Health(); err == nil {
		t.Fatalf("expected error when DB is nil")
	}
}

func TestPostgresService_Close_DBNil_NoError(t *testing.T) {
	s := &PostgresService{}
	if err := s.Close(); err != nil {
		t.Fatalf("expected no error on Close with nil DB, got %v", err)
	}
}
