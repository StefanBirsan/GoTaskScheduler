package proto

import (
	"encoding/json"
	"fmt"
)

// Task represents a task in the scheduler
type Task struct {
	Id        string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Name      string `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	IsRunning bool   `protobuf:"varint,3,opt,name=isRunning,proto3" json:"isRunning,omitempty"`
}

func (x *Task) Reset() { *x = Task{} }
func (x *Task) String() string {
	b, _ := json.Marshal(x)
	return string(b)
}
func (*Task) ProtoMessage() {}

func (x *Task) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

func (x *Task) GetName() string {
	if x != nil {
		return x.Name
	}
	return ""
}

func (x *Task) GetIsRunning() bool {
	if x != nil {
		return x.IsRunning
	}
	return false
}

// TaskId represents a task identifier
type TaskId struct {
	Id string `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
}

func (x *TaskId) Reset() { *x = TaskId{} }
func (x *TaskId) String() string {
	return fmt.Sprintf("TaskId{Id: %s}", x.Id)
}
func (*TaskId) ProtoMessage() {}

func (x *TaskId) GetId() string {
	if x != nil {
		return x.Id
	}
	return ""
}

// TaskResponse represents a response from task operations
type TaskResponse struct {
	Success bool   `protobuf:"varint,1,opt,name=success,proto3" json:"success,omitempty"`
	Message string `protobuf:"bytes,2,opt,name=message,proto3" json:"message,omitempty"`
	Task    *Task  `protobuf:"bytes,3,opt,name=task,proto3" json:"task,omitempty"`
}

func (x *TaskResponse) Reset() { *x = TaskResponse{} }
func (x *TaskResponse) String() string {
	b, _ := json.Marshal(x)
	return string(b)
}
func (*TaskResponse) ProtoMessage() {}

func (x *TaskResponse) GetSuccess() bool {
	if x != nil {
		return x.Success
	}
	return false
}

func (x *TaskResponse) GetMessage() string {
	if x != nil {
		return x.Message
	}
	return ""
}

func (x *TaskResponse) GetTask() *Task {
	if x != nil {
		return x.Task
	}
	return nil
}

// TaskList represents a list of tasks
type TaskList struct {
	Tasks []*Task `protobuf:"bytes,1,rep,name=tasks,proto3" json:"tasks,omitempty"`
}

func (x *TaskList) Reset() { *x = TaskList{} }
func (x *TaskList) String() string {
	b, _ := json.Marshal(x)
	return string(b)
}
func (*TaskList) ProtoMessage() {}

func (x *TaskList) GetTasks() []*Task {
	if x != nil {
		return x.Tasks
	}
	return nil
}

// Empty represents an empty message
type Empty struct{}

func (x *Empty) Reset()         { *x = Empty{} }
func (x *Empty) String() string { return "Empty{}" }
func (*Empty) ProtoMessage()    {}
