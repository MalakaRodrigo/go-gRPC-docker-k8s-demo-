package server

import (
	"context"
	"sync"

	taskpb "taskservice/gen/task"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TaskServer implements taskpb.TaskServiceServer with an in-memory store.
type TaskServer struct {
	taskpb.UnimplementedTaskServiceServer

	mu    sync.RWMutex
	tasks map[string]*taskpb.Task
}

func New() *TaskServer {
	return &TaskServer{tasks: make(map[string]*taskpb.Task)}
}

func (s *TaskServer) CreateTask(_ context.Context, req *taskpb.CreateTaskRequest) (*taskpb.Task, error) {
	if req.GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "title is required")
	}

	task := &taskpb.Task{Id: uuid.NewString(), Title: req.GetTitle()}

	s.mu.Lock()
	s.tasks[task.Id] = task
	s.mu.Unlock()

	return task, nil
}

func (s *TaskServer) GetTask(_ context.Context, req *taskpb.GetTaskRequest) (*taskpb.Task, error) {
	s.mu.RLock()
	task, ok := s.tasks[req.GetId()]
	s.mu.RUnlock()

	if !ok {
		return nil, status.Errorf(codes.NotFound, "task %q not found", req.GetId())
	}
	return task, nil
}

// ListTasks streams every task back to the client one message at a time.
func (s *TaskServer) ListTasks(_ *taskpb.ListTasksRequest, stream taskpb.TaskService_ListTasksServer) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, task := range s.tasks {
		if err := stream.Send(task); err != nil {
			return err
		}
	}
	return nil
}
