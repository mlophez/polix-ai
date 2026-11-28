package build

import demoyaml "example.com/app/examples/code/internal/app/demo/adapters/yaml"

// load reads the schema of demo from the entry, which only the out files may (GOARCH-9).
func load() demoyaml.Table { return demoyaml.Table{} }
