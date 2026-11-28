// Package miss: a use case that reads other and does not list it in its document (GOARCH-55).
package miss

// query reads the table of other.
const query = `SELECT name FROM others`
