package jobtracker

import (
	"testing"
)

func TestNewApplication(t *testing.T) {
	got, err := NewApplication("Acme", "Go Intern", "")
	want := Application{
		Company: "Acme",
		Role:    "Go Intern",
		Stage:   "applied",
	}

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if got.Company != want.Company {
		t.Errorf("got %q, want %q", got.Company, want.Company)
	}
	if got.Role != want.Role {
		t.Errorf("got %q, want %q", got.Role, want.Role)
	}
	if got.Stage != "applied" {
		t.Errorf("got %q, want %q", got.Stage, "applied")
	}

}
