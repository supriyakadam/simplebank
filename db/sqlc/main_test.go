package db

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/supriyakadam/simplebank/util"
)

var testQueries *Queries
var testDB *pgxpool.Pool
var testStore Store

func TestMain(m *testing.M) {
	config, errConfig := util.LoadConfig("../..")
	if errConfig != nil {
		log.Fatal("cannot load config:", errConfig)
	}
	var err error
	testDB, err = pgxpool.New(context.Background(), config.DBSource)
	if err != nil {
		log.Fatal("cannot connect to db:", err)
	}

	// Verify the database is actually reachable before running tests
	if err = testDB.Ping(context.Background()); err != nil {
		log.Fatal("cannot ping db:", err)
	}

	testQueries = New(testDB)
	testStore = NewStore(testDB)
	code := m.Run()

	testDB.Close()
	os.Exit(code)
}
