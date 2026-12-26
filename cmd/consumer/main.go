package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // Blank import registers the driver
	"github.com/twmb/franz-go/pkg/kgo"
)

func insert(db *sqlx.DB) {
	_, err := db.Exec("INSERT INTO jobs (status) VALUES ($1)", "pending")
	if err != nil {
		panic(err)
	}
}

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		panic("DATABASE_URL environment variable is not set")
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	insert(db)

	// kafka stuff
	seeds := []string{"kafka:9092"}
	kafka, err := kgo.NewClient(
		kgo.SeedBrokers(seeds...),
		kgo.ConsumerGroup("consumers"),
		kgo.ConsumeTopics("jobs"),
	)
	if err != nil {
		panic(err)
	}
	defer kafka.Close()

	ctx := context.Background()

	for {
		fetches := kafka.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			panic(fmt.Sprint(errs))
		}

		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()
			fmt.Println(string(record.Value), " received")
			if err := kafka.CommitRecords(ctx, record); err != nil {
				panic(err)
			}
		}
	}
}
