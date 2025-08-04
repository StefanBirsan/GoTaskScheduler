package main

import (
	"context"
	"log"
	"time"

	pb "github.com/example/taskscheduler/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to API service
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewTaskServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// Test creating a task
	log.Println("Creating task...")
	task := &pb.Task{
		Id:   "task-1",
		Name: "My First Task",
	}

	createResp, err := client.CreateTask(ctx, task)
	if err != nil {
		log.Fatalf("Failed to create task: %v", err)
	}
	log.Printf("Create response: %+v", createResp)

	// Test getting all tasks
	log.Println("\nGetting all tasks...")
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	allTasks, err := client.GetAllTasks(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Failed to get tasks: %v", err)
	}
	log.Printf("All tasks: %+v", allTasks)

	// Test scheduling a task
	log.Println("\nScheduling task...")
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	scheduleResp, err := client.ScheduleTask(ctx, &pb.TaskId{Id: "task-1"})
	if err != nil {
		log.Fatalf("Failed to schedule task: %v", err)
	}
	log.Printf("Schedule response: %+v", scheduleResp)

	// Test getting running tasks
	log.Println("\nGetting running tasks...")
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	runningTasks, err := client.GetRunningTasks(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Failed to get running tasks: %v", err)
	}
	log.Printf("Running tasks: %+v", runningTasks)

	// Test unscheduling a task
	log.Println("\nUnscheduling task...")
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	unscheduleResp, err := client.UnscheduleTask(ctx, &pb.TaskId{Id: "task-1"})
	if err != nil {
		log.Fatalf("Failed to unschedule task: %v", err)
	}
	log.Printf("Unschedule response: %+v", unscheduleResp)

	// Test deleting a task
	log.Println("\nDeleting task...")
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	deleteResp, err := client.DeleteTask(ctx, &pb.TaskId{Id: "task-1"})
	if err != nil {
		log.Fatalf("Failed to delete task: %v", err)
	}
	log.Printf("Delete response: %+v", deleteResp)
}
