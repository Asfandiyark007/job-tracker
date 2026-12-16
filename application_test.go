package jobtracker

import (
	"testing"
)

func TestNewApplication(t *testing.T) {
	t.Run("Default application values", func(t *testing.T) {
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
	})

	t.Run("Different application values", func(t *testing.T) {
		got, err := NewApplication("Google", "Backend", "")
		want := Application{
			Company: "Google",
			Role:    "backend",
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
	})

}
func TestNewApplicationValidtion(t *testing.T) {
	testCases := []struct {
		name    string
		company string
		role    string
		wantErr bool
	}{
		{
			name:    "Empty company",
			company: "",
			role:    "Go Intern",
			wantErr: true,
		},

		{
			name:    "Whitespace company",
			company: "    ",
			role:    "Go Intern",
			wantErr: true,
		},
		{
			name:    "empty role",
			company: "Acme",
			role:    "",
			wantErr: true,
		},

		{
			name:    "Whitespace role",
			company: "Acme",
			role:    "    ",
			wantErr: true,
		},

		{
			name:    "Valid appliction",
			company: "Acme",
			role:    "Go Intern",
			wantErr: false,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.name, func(t *testing.T) {
			_, err := NewApplication(tC.company, tC.role, "")
			if (err != nil) != tC.wantErr {
				t.Errorf("New Appliction() error = %v, wantErr=%v", err, tC.wantErr)
			}
		})
	}
}
