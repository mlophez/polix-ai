// Package sqlite: the storage of other on SQLite.
package sqlite

// ddl creates the table of other.
const ddl = `CREATE TABLE IF NOT EXISTS others (id TEXT PRIMARY KEY, name TEXT)`
