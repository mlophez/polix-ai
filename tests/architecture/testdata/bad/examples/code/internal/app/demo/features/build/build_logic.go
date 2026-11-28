package build

import "example.com/app/examples/code/internal/app/demo"

// Decide creates the aggregate, as only the logic does, and returns its zero value with an error (GOARCH-51).
func Decide(name string) (demo.Demo, error) {
	d, err := demo.NewDemo(name)
	if err != nil {
		return demo.Demo{}, err
	}
	return d, nil
}
