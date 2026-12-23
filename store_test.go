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
		ID:      1,
	}
	app2 := Application{
		Company: "Google",
		Role:    "Go Intern",
		Stage:   "interview",
		ID:      2,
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

	t.Run("Get ID", func(t *testing.T) {

		saved := store.Save(app1)

		t.Run("Existing ID", func(t *testing.T) {
			got, err := store.Get(saved.ID)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.Company != saved.Company {
				t.Errorf("got %s, want %s", got.Company, saved.Company)
			}
		})

		t.Run("Missing ID", func(t *testing.T) {
			_, err := store.Get(999)

			if err != ErrNotFound {
				t.Errorf("got error %v, want %v", err, ErrNotFound)
			}
		})
	})

	t.Run("Retrieve list", func(t *testing.T) {
		store := NewStore()
		got := store.List()

		if len(got) != 0 {
			t.Errorf("got %d, wanted 0", len(got))
		}
	})

	t.Run("List two saved records", func(t *testing.T) {
		store := NewStore()
		store.Save(app1)
		store.Save(app2)

		got := len(store.List())
		want := 2

		if got != want {
			t.Errorf("got %d,want %d", got, want)
		}
	})

	t.Run("List sorted by ID", func(t *testing.T) {
		store := NewStore()
		store.Save(app1)
		store.Save(app2)

		got := store.List()

		// if we run this 100 times this should fail (go test -run 'TestStore/List_sorted_by_ID' -count=100)
		// if we did not sort before this.
		if got[0].ID != 1 {
			t.Errorf("got %d, want %d", got[0].ID, 1)
		}

		if got[1].ID != 2 {
			t.Errorf("got %d, want %d", got[1].ID, 2)
		}

	})

	t.Run("Changing returned slice leaves store unchanged", func(t *testing.T) {
		store := NewStore()
		saved := store.Save(app1)

		got := store.List()

		got[0].Company = "Microsoft"
		want, err := store.Get(saved.ID)
		if err != nil {
			t.Fatalf("Fatal Error: Get(), %q", err)
		}

		if want.Company != app1.Company {
			t.Errorf("got %q, want %q", want.Company, app1.Company)
		}

	})

}
