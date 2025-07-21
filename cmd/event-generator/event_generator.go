package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
	"strings"

	"github.com/schollz/progressbar/v3"
	"github.com/brianvoe/gofakeit/v7"

	"gitlab.com/headway-inc/platform/internship-backend-track/team-projects/gopher-inc/event-tracking-system/internal/logger"
)

type EventBody struct {
	EventName  string                 `json:"event_name"`
	Timestamp  string                 `json:"timestamp"`
	ProjectID  string                 `json:"project_id"`
	Properties map[string]interface{} `json:"properties"`
}

type EventGenerator struct {
	client     *http.Client
	url        string
	projectId  string
	intervalMs int
	bar        *progressbar.ProgressBar
	logger     logger.Interface
}

func NewEventGenerator(url string, intervalMs int, projectId string, logg logger.Interface) *EventGenerator {
	return &EventGenerator{
		client:     &http.Client{},
		url:        url,
		projectId:	projectId,
		intervalMs: intervalMs,
		logger:     logg,
	}
}

func (eg *EventGenerator) SetProgressBar(bar *progressbar.ProgressBar) {
	eg.bar = bar
}

func (eg *EventGenerator) sendEvent() error {

	event := EventBody{
		EventName: gofakeit.RandomString([]string{"click", "view", "purchase", "signup"}),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		ProjectID: eg.projectId,
		Properties: map[string]interface{}{
			"user_id": gofakeit.UUID(),
			"source":  gofakeit.RandomString([]string{"landing_page", "ad", "referral"}),
			"favorite fruit": gofakeit.Fruit(),
		},
	}

	bodyBytes, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	resp, err := eg.client.Post(
		eg.url,
		"application/json",
		strings.NewReader(string(bodyBytes)),
	)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			eg.logger.Error("error closing response body", "err", err)
		}
	}()
	if eg.bar != nil {
		_ = eg.bar.Add(1)
	}
	return nil
}

func (eg *EventGenerator) worker(ctx context.Context, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	
	ticker := time.NewTicker(time.Duration(eg.intervalMs) * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case _, ok := <-jobs:
			if !ok {
				return
			}
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
			if err := eg.sendEvent(); err != nil {
				eg.logger.Error("Worker error", "err", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func (eg *EventGenerator) Run(ctx context.Context, count, workers int) error {
	jobs := make(chan int, count)
	var wg sync.WaitGroup

	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go eg.worker(ctx, jobs, &wg)
	}

	go func() {
		defer close(jobs)
		for i := 1; i <= count; i++ {
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	wg.Wait()
	return nil
}
