package read

import (
	otheryaml "example.com/app/examples/code/internal/app/other/adapters/yaml"
)

// query reads the table of other.
const query = `SELECT name FROM others`

var _ = otheryaml.Table{}
