package main

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	taskpb "taskservice/gen/task"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	addr := os.Getenv("SERVER_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}

	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := taskpb.NewTaskServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	created, err := client.CreateTask(ctx, &taskpb.CreateTaskRequest{Title: "learn gRPC"})
	if err != nil {
		log.Fatalf("CreateTask: %v", err)
	}
	log.Printf("created: %+v", created)

	got, err := client.GetTask(ctx, &taskpb.GetTaskRequest{Id: created.Id})
	if err != nil {
		log.Fatalf("GetTask: %v", err)
	}
	log.Printf("fetched: %+v", got)

	stream, err := client.ListTasks(ctx, &taskpb.ListTasksRequest{})
	if err != nil {
		log.Fatalf("ListTasks: %v", err)
	}
	for {
		task, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("stream recv: %v", err)
		}
		log.Printf("listed: %+v", task)
	}
}
