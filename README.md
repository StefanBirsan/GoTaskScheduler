# Task Scheduler Backend

A Go-based task scheduler application with two microservices communicating via gRPC and RabbitMQ.

## Architecture

- **API Service** (port 50051): Handles HTTP/gRPC requests and forwards them to the scheduler
- **Scheduler Service** (port 50052): Manages in-memory task storage and handles scheduling logic
- **RabbitMQ**: Message broker for async scheduling and fanout notifications

## Prerequisites

- Go 1.21+
- Docker (for RabbitMQ)

## Quick Start

### 1. Start RabbitMQ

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
