package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	pb "github.com/example/taskscheduler/proto"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

type SchedulerServer struct {
	pb.UnimplementedTaskServiceServer
	tasks    map[string]*pb.Task
	mu       sync.RWMutex
	rabbitmq *amqp.Connection
	channel  *amqp.Channel
}

func NewSchedulerServer() *SchedulerServer {
	// Connect to RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	err = ch.ExchangeDeclare(
		"task_notifications",
		"fanout",
		true,
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	// Declare scheduling queue
	_, err = ch.QueueDeclare(
		"task_scheduling", // name
		true,              // durable
		false,             // delete when unused
		false,             // exclusive
		false,             // no-wait
		nil,               // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	return &SchedulerServer{
		tasks:    make(map[string]*pb.Task),
		rabbitmq: conn,
		channel:  ch,
	}
}

func (s *SchedulerServer) CreateTask(ctx context.Context, task *pb.Task) (*pb.TaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[task.Id]; exists {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task already exists",
		}, nil
	}

	// store task in memory
	s.tasks[task.Id] = &pb.Task{
		Id:        task.Id,
		Name:      task.Name,
		IsRunning: false, // New tasks are not running by default
	}

	log.Printf("Created task: %s (%s)", task.Id, task.Name)

	return &pb.TaskResponse{
		Success: true,
		Message: "Task created successfully",
		Task:    s.tasks[task.Id],
	}, nil
}

func (s *SchedulerServer) DeleteTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskId.Id]
	if !exists {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task not found",
		}, nil
	}

	delete(s.tasks, taskId.Id)
	log.Printf("Deleted task: %s", taskId.Id)

	return &pb.TaskResponse{
		Success: true,
		Message: "Task deleted successfully",
		Task:    task,
	}, nil
}

func (s *SchedulerServer) GetAllTasks(ctx context.Context, empty *pb.Empty) (*pb.TaskList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*pb.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return &pb.TaskList{Tasks: tasks}, nil
}

func (s *SchedulerServer) GetRunningTasks(ctx context.Context, empty *pb.Empty) (*pb.TaskList, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var runningTasks []*pb.Task
	for _, task := range s.tasks {
		if task.IsRunning {
			runningTasks = append(runningTasks, task)
		}
	}

	return &pb.TaskList{Tasks: runningTasks}, nil
}

func (s *SchedulerServer) ScheduleTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskId.Id]
	if !exists {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task not found",
		}, nil
	}

	if task.IsRunning {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task is already running",
		}, nil
	}

	// Set task as running
	task.IsRunning = true

	// Send async message to RabbitMQ for scheduling
	message := fmt.Sprintf(`{"action":"schedule","taskId":"%s","taskName":"%s"}`, task.Id, task.Name)
	err := s.channel.Publish(
		"",                // exchange
		"task_scheduling", // routing key
		false,             // mandatory
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(message),
		})
	if err != nil {
		log.Printf("Failed to publish scheduling message: %v", err)
	}

	// Send fanout notification to all API services
	notificationMessage := fmt.Sprintf(`{"event":"task_scheduled","taskId":"%s","taskName":"%s"}`, task.Id, task.Name)
	err = s.channel.Publish(
		"task_notifications", // exchange
		"",                   // routing key (ignored for fanout)
		false,                // mandatory
		false,                // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(notificationMessage),
		})
	if err != nil {
		log.Printf("Failed to publish notification: %v", err)
	}

	log.Printf("Scheduled task: %s (%s)", task.Id, task.Name)

	return &pb.TaskResponse{
		Success: true,
		Message: "Task scheduled successfully",
		Task:    task,
	}, nil
}

func (s *SchedulerServer) UnscheduleTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskId.Id]
	if !exists {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task not found",
		}, nil
	}

	if !task.IsRunning {
		return &pb.TaskResponse{
			Success: false,
			Message: "Task is not running",
		}, nil
	}

	// Set task as not running
	task.IsRunning = false

	// Send async message to RabbitMQ for unscheduling
	message := fmt.Sprintf(`{"action":"unschedule","taskId":"%s","taskName":"%s"}`, task.Id, task.Name)
	err := s.channel.Publish(
		"",                // exchange
		"task_scheduling", // routing key
		false,             // mandatory
		false,             // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(message),
		})
	if err != nil {
		log.Printf("Failed to publish unscheduling message: %v", err)
	}

	// Send fanout notification to all API services
	notificationMessage := fmt.Sprintf(`{"event":"task_unscheduled","taskId":"%s","taskName":"%s"}`, task.Id, task.Name)
	err = s.channel.Publish(
		"task_notifications", // exchange
		"",                   // routing key (ignored for fanout)
		false,                // mandatory
		false,                // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(notificationMessage),
		})
	if err != nil {
		log.Printf("Failed to publish notification: %v", err)
	}

	log.Printf("Unscheduled task: %s (%s)", task.Id, task.Name)

	return &pb.TaskResponse{
		Success: true,
		Message: "Task unscheduled successfully",
		Task:    task,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	scheduler := NewSchedulerServer()
	pb.RegisterTaskServiceServer(s, scheduler)
	log.Println("Scheduler gRPC server listening on :50052")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
