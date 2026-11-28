// Package undoc: a use case that reads other and has no document (GOARCH-55).
package undoc

// query reads the table of other.
const query = `SELECT name FROM others`
