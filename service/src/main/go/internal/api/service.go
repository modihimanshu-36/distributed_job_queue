package service

import (
	"context"
	"distributed-job-queue/internal/model"
	"distributed-job-queue/internal/queue"
	"encoding/json"
	"fmt"
	"net/http"
)

const port = "8080"

func New() *http.Server {
	server, e := NewHttpServer()
	if e != nil {
		fmt.Println("Error creating a server", e)
	}
	fmt.Println("New Server Create using http.NewServeMux()")

	return server

}

func NewHttpServer() (*http.Server, error) {
	mux := http.NewServeMux()

	mux.Handle(http.MethodPost+" "+"/api/v1/job", http.HandlerFunc(enqueue))

	return &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}, nil
}

func Start(server *http.Server) error {
	fmt.Println("Starting the APi server on port:" + port)
	err := server.ListenAndServe()

	if err != nil {
		fmt.Println("Error starting server")
		return err
	}

	return nil
}

func Shutdown(server *http.Server) error {
	fmt.Println("Shutting down server gracefully")
	ctx := context.Background()
	return server.Shutdown(ctx)
}

func enqueue(rw http.ResponseWriter, r *http.Request) {
	var jobPayload model.Job
	err := json.NewDecoder(r.Body).Decode(&jobPayload)
	if err != nil {
		fmt.Println("Error reading request body with error:", err)
		return
	}
	data, err := json.Marshal(jobPayload)

	if err != nil {
		fmt.Println("Error marshaling payload")
		return
	}

	if err = queue.Enqueue(context.Background(), data); err != nil {
		fmt.Println("Error pushing data to redis")
		return
	}

	rw.WriteHeader(http.StatusAccepted)
	json.NewEncoder(rw).Encode(map[string]string{
		"job_id": jobPayload.ID,
		"status": "queued",
	})

}
