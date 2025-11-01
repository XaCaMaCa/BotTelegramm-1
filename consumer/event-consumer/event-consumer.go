package event_consumer

import (
	"log"
	"my_BotManan/clients/evens"
	"time"
)

type Consumer struct {
	processor evens.Processor
	batchSize int
	fetcher   evens.Fetcher
}

func NewConsumer(processor evens.Processor, batchSize int, fetcher evens.Fetcher) *Consumer {
	return &Consumer{
		processor: processor,
		batchSize: batchSize,
		fetcher:   fetcher,
	}
}

func (c *Consumer) Start() error {
	for {
		gotEvents, err := c.fetcher.Fetch(c.batchSize)
		if err != nil {
			log.Printf("error fetching events: %s", err.Error())
			continue
		}
		if len(gotEvents) == 0 {
			time.Sleep(1 * time.Second)
			continue
		}
		if err := c.processEvents(gotEvents); err != nil {
			log.Printf("error processing events: %s", err.Error())
			continue
		}
	}
}

func (c *Consumer) processEvents(events []evens.Event) error {
	for _, event := range events {
		if err := c.processor.Process(event); err != nil {
			log.Printf("error processing event: %s", err.Error())
			continue
		}
	}
	return nil
}
