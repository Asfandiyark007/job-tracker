package jobtracker

import (
	"fmt"
	"strings"
)

type Application struct {
	ID      int
	Company string
	Role    string
	Stage   string
}

func NewApplication(company, role string) (Application, error) {
	if strings.TrimSpace(company) == "" {
		return Application{}, fmt.Errorf("company can not be empty")
	}

	if strings.TrimSpace(role) == "" {
		return Application{}, fmt.Errorf("role can not be empty")
	}

	return Application{
		Company: company,
		Role:    role,
		Stage:   "applied",
	}, nil

}
