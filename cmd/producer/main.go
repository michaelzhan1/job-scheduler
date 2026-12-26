package main

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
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

	record := &kgo.Record{Topic: "jobs", Value: []byte("sample data")}
	if err := kafka.ProduceSync(ctx, record).FirstErr(); err != nil {
		panic(err)
	}
}
