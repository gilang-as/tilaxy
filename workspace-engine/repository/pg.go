package repository

import "github.com/jmoiron/sqlx"

type Postgres struct {
	ReadConn  *sqlx.DB
	WriteConn *sqlx.DB
}

func NewPostgres(readConn, writeConn *sqlx.DB) *Postgres {
	return &Postgres{
		ReadConn:  readConn,
		WriteConn: writeConn,
	}
}
