package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"distributed-job-queue/internal/model"

	"github.com/redis/go-redis/v9"
)

const queueName = "jobs_queue"

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// --- Handle graceful shutdown ---
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nWorker shutting down...")
		cancel()
	}()

	// --- Connect Redis ---
	opts := &redis.Options{
		Addr:     "redis-12456.crce206.ap-south-1-1.ec2.cloud.redislabs.com:12456",
		Username: "default",
		Password: "QFEsroa1KPUaELtugROBc9YqXWBKOb27",
		DB:       0,
	}

	rdb := redis.NewClient(opts)

	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Println("Redis connection failed:", err)
		return
	}

	fmt.Println("Worker started. Waiting for jobs...")

	// --- Worker Loop ---
	for {
		// Stop worker if context cancelled
		if ctx.Err() != nil {
			fmt.Println("Exiting worker loop...")
			return
		}

		// BRPOP blocks and waits for job
		result, err := rdb.BRPop(ctx, 5*time.Second, queueName).Result()

		if err == redis.Nil {
			// timeout, continue loop
			continue
		}

		if err != nil {
			fmt.Println("Error reading from Redis:", err)
			continue
		}

		jobJSON := result[1]

		var job model.Job
		if err := json.Unmarshal([]byte(jobJSON), &job); err != nil {
			fmt.Println("Invalid job payload:", err)
			continue
		}

		fmt.Println("🎯 New Job Received:")
		fmt.Printf("ID: %s\n", job.ID)
		fmt.Printf("Type: %s\n", job.Type)
		fmt.Printf("Payload: %s\n", string(job.Payload))
		fmt.Printf("Attempts: %d\n", job.Attempts)
	}
}
