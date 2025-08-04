package proto

import "context"

// TaskServiceServer is the server API for TaskService service.
type TaskServiceServer interface {
	CreateTask(context.Context, *Task) (*TaskResponse, error)
	DeleteTask(context.Context, *TaskId) (*TaskResponse, error)
	GetAllTasks(context.Context, *Empty) (*TaskList, error)
	GetRunningTasks(context.Context, *Empty) (*TaskList, error)
	ScheduleTask(context.Context, *TaskId) (*TaskResponse, error)
	UnscheduleTask(context.Context, *TaskId) (*TaskResponse, error)
}

// TaskServiceClient is the client API for TaskService service.
type TaskServiceClient interface {
	CreateTask(ctx context.Context, in *Task) (*TaskResponse, error)
	DeleteTask(ctx context.Context, in *TaskId) (*TaskResponse, error)
	GetAllTasks(ctx context.Context, in *Empty) (*TaskList, error)
	GetRunningTasks(ctx context.Context, in *Empty) (*TaskList, error)
	ScheduleTask(ctx context.Context, in *TaskId) (*TaskResponse, error)
	UnscheduleTask(ctx context.Context, in *TaskId) (*TaskResponse, error)
}

// UnimplementedTaskServiceServer can be embedded to have forward compatible implementations.
type UnimplementedTaskServiceServer struct{}

func (UnimplementedTaskServiceServer) CreateTask(context.Context, *Task) (*TaskResponse, error) {
	return nil, nil
}
func (UnimplementedTaskServiceServer) DeleteTask(context.Context, *TaskId) (*TaskResponse, error) {
	return nil, nil
}
func (UnimplementedTaskServiceServer) GetAllTasks(context.Context, *Empty) (*TaskList, error) {
	return nil, nil
}
func (UnimplementedTaskServiceServer) GetRunningTasks(context.Context, *Empty) (*TaskList, error) {
	return nil, nil
}
func (UnimplementedTaskServiceServer) ScheduleTask(context.Context, *TaskId) (*TaskResponse, error) {
	return nil, nil
}
func (UnimplementedTaskServiceServer) UnscheduleTask(context.Context, *TaskId) (*TaskResponse, error) {
	return nil, nil
}
