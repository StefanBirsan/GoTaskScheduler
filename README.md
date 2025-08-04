# Task Scheduler Backend

A Go-based task scheduler application with two microservices communicating via gRPC and RabbitMQ.

## Architecture

- **API Service** (port 50051): Handles HTTP/gRPC requests and forwards them to the scheduler
- **Scheduler Service** (port 50052): Manages in-memory task storage and handles scheduling logic
- **RabbitMQ**: Message broker for async scheduling and fanout notifications

## Prerequisites

- Go 1.21+
- Docker (for RabbitMQ)
- Make (optional, for convenience commands)

## Quick Start

### 1. Start RabbitMQ

Using Docker Compose:
```bash
docker-compose up -d rabbitmq
```

Or manually:
```bash
docker run -d --name rabbitmq-management -p 5672:5672 -p 15672:15672 rabbitmq:3-management
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Run the Services

In separate terminals:

**Terminal 1 - Scheduler Service:**
```bash
go run ./scheduler
```

**Terminal 2 - API Service:**
```bash
go run ./api
```

**Terminal 3 - Test Client:**
```bash
go run ./client
```

## API Endpoints (gRPC)

The services expose the following gRPC methods:

- `CreateTask(Task) -> TaskResponse` - Create a new task
- `DeleteTask(TaskId) -> TaskResponse` - Delete a task
- `GetAllTasks(Empty) -> TaskList` - Get all tasks
- `GetRunningTasks(Empty) -> TaskList` - Get only running tasks
- `ScheduleTask(TaskId) -> TaskResponse` - Schedule a task (set IsRunning=true)
- `UnscheduleTask(TaskId) -> TaskResponse` - Unschedule a task (set IsRunning=false)

## Features

### ✅ Implemented Features

1. **gRPC Communication**: API service forwards requests to scheduler service
2. **In-Memory Task Storage**: Scheduler stores tasks in memory with thread safety
3. **RabbitMQ Integration**: 
   - Async scheduling/unscheduling messages
   - Fanout notifications to all API service instances
4. **Task Management**: Create, delete, get all, get running tasks
5. **Scheduling**: Set/unset IsRunning flag with async notifications

### 🔄 Communication Flow

1. **API Calls**: Client → API Service → Scheduler Service (gRPC)
2. **Scheduling**: Scheduler Service → RabbitMQ queue (async)
3. **Notifications**: Scheduler Service → RabbitMQ fanout → All API Services

### 📊 RabbitMQ Queues

- **task_scheduling**: Direct queue for scheduling messages
- **task_notifications**: Fanout exchange for broadcasting events

## Project Structure

```
.
├── api/                    # API service (gRPC proxy)
├── scheduler/              # Scheduler service (core logic)
├── client/                 # Test client
├── proto/                  # Protobuf definitions and generated code
├── docker-compose.yml      # RabbitMQ setup
├── Makefile               # Development commands
└── README.md              # This file
```

## Make Commands

```bash
make help           # Show available commands
make build          # Build all services
make run-scheduler  # Run scheduler service
make run-api        # Run API service
make run-client     # Run test client
make rabbitmq-up    # Start RabbitMQ
make rabbitmq-down  # Stop RabbitMQ
make clean          # Clean build artifacts
```

## Development

### Adding New Features

1. Update `proto/tasks.proto` for new gRPC methods
2. Regenerate protobuf code: `make proto` (requires protoc)
3. Implement methods in both services
4. Update client for testing

### Monitoring

- **RabbitMQ Management UI**: http://localhost:15672 (guest/guest)
- **Service Logs**: Check terminal outputs for operation logs

## Testing

Run the test client to verify all functionality:

```bash
go run ./client
```

This will:
1. Create a task
2. List all tasks
3. Schedule the task
4. List running tasks
5. Unschedule the task
6. Delete the task

## Scaling

To deploy multiple API service instances (for fanout testing):

```bash
# Terminal 1: API instance on port 50051
go run ./api

# Terminal 2: API instance on port 50053
API_PORT=50053 go run ./api
```

Both instances will receive fanout notifications when tasks are scheduled/unscheduled.

## Troubleshooting

### RabbitMQ Connection Issues
- Ensure RabbitMQ is running: `docker ps`
- Check logs: `docker-compose logs rabbitmq`

### gRPC Connection Issues
- Ensure scheduler service is running on port 50052
- Check for port conflicts

### Build Issues
- Run `go mod tidy` to sync dependencies
- Ensure Go 1.21+ is installed
