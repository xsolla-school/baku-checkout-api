package db

import (
    "database/sql"
    "log"

    _ "github.com/lib/pq"
	// it for side effects, it registers the postgres driver with the database/sql package
)

func Connect(databaseURL string) *sql.DB {
    conn, err := sql.Open("postgres", databaseURL)
    if err != nil {
        log.Fatalf("failed to open db connection: %v", err)
    }

    if err := conn.Ping(); err != nil {
        log.Fatalf("failed to ping db: %v", err)
		// conn.Ping is real connection test, it will return error if the database is not reachable
		//but sql.Open is kinda lazy connection, it means it prepares connection but doesn't connect to the database yet, so it won't return error if the database is not reachable
		// *sql.DB is a connection pool,  and also object 
    }

    return conn
}