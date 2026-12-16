package jobtracker

type Application struct {
	Company string
	Role    string
	Stage   string
}

func NewApplication(company, role string) (Application, error) {

	return Application{
		Company: company,
		Role:    role,
		Stage:   "applied",
	}, nil

}
