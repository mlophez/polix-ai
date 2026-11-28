// Package build: the entry of a use case of the reference module that builds the aggregate itself (GOARCH-51).
package build

import "example.com/app/examples/code/internal/app/demo"

// Run builds demos the three ways only others may.
func Run() (demo.Demo, error) {
	var err error
	_, err = demo.NewDemo("a")
	if err != nil {
		return demo.Demo{}, err
	}
	_, _ = demo.RehydrateDemo("b")
	return demo.Demo{Name: "c"}, nil
}
