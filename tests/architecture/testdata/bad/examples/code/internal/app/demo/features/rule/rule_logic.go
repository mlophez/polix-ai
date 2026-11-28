package rule

import (
	"errors"
	"strings"

	"example.com/app/examples/code/internal/app/demo"
)

// limit is a rule written in the logic, not in the domain.
const limit = 3

// Decide writes rules of its own instead of composing the domain (GOARCH-56).
func Decide(name string) (demo.Demo, error) {
	if len(name) > limit {
		return demo.Demo{}, errors.New("too long")
	}
	clean := strings.TrimSpace(name)
	d, err := demo.NewDemo(clean + "!")
	if err != nil {
		return demo.Demo{}, nil
	}
	d.Name = clean
	return d, nil
}
