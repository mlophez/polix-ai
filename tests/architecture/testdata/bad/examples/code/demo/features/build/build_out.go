package build

import "os"

// Save writes in place, which may leave half a file (GOARCH-52).
func Save(p string) error { return os.WriteFile(p, nil, 0o644) }
