package jobtracker

type Store struct {
	apps   map[int]Application
	nextID int
}

func NewStore() *Store {
	return &Store{
		apps:   make(map[int]Application),
		nextID: 1,
	}
}

func (s *Store) Save(app Application) Application {
	app.ID = s.nextID
	s.apps[app.ID] = app
	s.nextID++
	return app
}
