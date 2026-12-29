package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supriyakadam/simplebank/api"
	db "github.com/supriyakadam/simplebank/db/sqlc"
	"github.com/supriyakadam/simplebank/util"
)

func main() {
	config, err := util.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}
	conn, err := pgxpool.New(context.Background(), config.DBSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	store := db.NewStore(conn)
	server, serverCreateErr := api.NewServer(config, store)
	if serverCreateErr != nil {
		log.Fatal("cannot create server:", serverCreateErr)
	}
	serverErr := server.Start(config.ServerAddress)
	if serverErr != nil {
		log.Fatal("cannot start server:", serverErr)
	}
}
