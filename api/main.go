package main

import (
	"context"
	"log"
	"net"

	pb "github.com/example/taskscheduler/proto"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type APIServer struct {
	pb.UnimplementedTaskServiceServer
	schedulerClient pb.TaskServiceClient
	rabbitmq        *amqp.Connection
	channel         *amqp.Channel
}

func NewAPIServer() *APIServer {
	// Connect to scheduler service via gRPC
	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect to scheduler service: %v", err)
	}

	schedulerClient := pb.NewTaskServiceClient(conn)

	// Connect to RabbitMQ for notifications
	rabbitmqConn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	ch, err := rabbitmqConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	// Declare the fanout exchange
	err = ch.ExchangeDeclare(
		"task_notifications", // name
		"fanout",             // type
		true,                 // durable
		false,                // auto-deleted
		false,                // internal
		false,                // no-wait
		nil,                  // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange: %v", err)
	}

	return &APIServer{
		schedulerClient: schedulerClient,
		rabbitmq:        rabbitmqConn,
		channel:         ch,
	}
}

// Forward gRPC calls to scheduler service
func (s *APIServer) CreateTask(ctx context.Context, task *pb.Task) (*pb.TaskResponse, error) {
	return s.schedulerClient.CreateTask(ctx, task)
}

func (s *APIServer) DeleteTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	return s.schedulerClient.DeleteTask(ctx, taskId)
}

func (s *APIServer) GetAllTasks(ctx context.Context, empty *pb.Empty) (*pb.TaskList, error) {
	return s.schedulerClient.GetAllTasks(ctx, empty)
}

func (s *APIServer) GetRunningTasks(ctx context.Context, empty *pb.Empty) (*pb.TaskList, error) {
	return s.schedulerClient.GetRunningTasks(ctx, empty)
}

func (s *APIServer) ScheduleTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	return s.schedulerClient.ScheduleTask(ctx, taskId)
}

func (s *APIServer) UnscheduleTask(ctx context.Context, taskId *pb.TaskId) (*pb.TaskResponse, error) {
	return s.schedulerClient.UnscheduleTask(ctx, taskId)
}

// Listen for RabbitMQ notifications
func (s *APIServer) startNotificationListener() {
	// Create a temporary queue for this API service instance
	q, err := s.channel.QueueDeclare(
		"",    // the name
		false, // durable
		false, // delete when unused
		true,  // exclusive
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Bind the queue to the fanout exchange
	err = s.channel.QueueBind(
		q.Name,               // queue name
		"",                   // routing key (ignored for fanout)
		"task_notifications", // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind queue: %v", err)
	}

	// Consume messages
	msgs, err := s.channel.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	go func() {
		for msg := range msgs {
			log.Printf("Received notification: %s", msg.Body)
			// Here you could process the notification, update caches, etc.
		}
	}()

	log.Println("Started RabbitMQ notification listener")
}

func main() {
	// Create API server
	apiServer := NewAPIServer()

	// Start notification listener
	apiServer.startNotificationListener()

	// Start gRPC server
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterTaskServiceServer(s, apiServer)

	log.Println("API gRPC server listening on :50051")
	log.Println("Connected to scheduler service on :50052")
	log.Println("Listening for RabbitMQ notifications")

	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
