// Package util imports text, which imports it back (GOARCH-7).
package util

import "example.com/app/internal/pkg/text"

var _ = text.Cut
