package proto

import (
	"context"

	"google.golang.org/grpc"
)

type taskServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewTaskServiceClient(cc grpc.ClientConnInterface) TaskServiceClient {
	return &taskServiceClient{cc}
}

func (c *taskServiceClient) CreateTask(ctx context.Context, in *Task) (*TaskResponse, error) {
	out := new(TaskResponse)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/CreateTask", in, out)
	return out, err
}

func (c *taskServiceClient) DeleteTask(ctx context.Context, in *TaskId) (*TaskResponse, error) {
	out := new(TaskResponse)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/DeleteTask", in, out)
	return out, err
}

func (c *taskServiceClient) GetAllTasks(ctx context.Context, in *Empty) (*TaskList, error) {
	out := new(TaskList)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/GetAllTasks", in, out)
	return out, err
}

func (c *taskServiceClient) GetRunningTasks(ctx context.Context, in *Empty) (*TaskList, error) {
	out := new(TaskList)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/GetRunningTasks", in, out)
	return out, err
}

func (c *taskServiceClient) ScheduleTask(ctx context.Context, in *TaskId) (*TaskResponse, error) {
	out := new(TaskResponse)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/ScheduleTask", in, out)
	return out, err
}

func (c *taskServiceClient) UnscheduleTask(ctx context.Context, in *TaskId) (*TaskResponse, error) {
	out := new(TaskResponse)
	err := c.cc.Invoke(ctx, "/taskscheduler.TaskService/UnscheduleTask", in, out)
	return out, err
}
