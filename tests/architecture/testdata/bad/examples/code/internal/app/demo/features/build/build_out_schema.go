package build

import demoyaml "example.com/app/examples/code/internal/app/demo/adapters/yaml"

// rows reads the schema demo exports, as an out file of the reference module may (GOARCH-9).
func rows() demoyaml.Table { return demoyaml.Table{Path: "demos.yaml"} }

// save writes through the Repository of demo, which an out file never uses: the entry has the Store (GOARCH-9).
func save() error {
	return demoyaml.Repository{Path: "demos.yaml"}.Save()
}
