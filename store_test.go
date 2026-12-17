package jobtracker

import (
	"testing"
)

func TestStore(t *testing.T) {

	store := NewStore()

	app1 := Application{
		Company: "Acme",
		Role:    "backend",
		Stage:   "Applied",
	}
	app2 := Application{
		Company: "Google",
		Role:    "Go Intern",
		Stage:   "interview",
	}

	saved1 := store.Save(app1)
	saved2 := store.Save(app2)

	t.Run("Same  ID#1 ", func(t *testing.T) {
		got := saved1.ID
		want := 1

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
	t.Run("same ID#2", func(t *testing.T) {
		got := saved2.ID
		want := 2

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
	t.Run("Different IDs", func(t *testing.T) {
		if saved1.ID == saved2.ID {
			t.Errorf("Got same IDs %d, want different IDs %d", saved1.ID, saved2.ID)
		}
	})

}
