package server 
import(
	"context"
	"sync"
	"time"
	"github.com/google/uuid"
	pb "github.com/ayushvyasgit/grpc-tasks/gen"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TaskServer struct {
    pb.UnimplementedTaskServiceServer

    mu    sync.RWMutex        // protects the map from concurrent access
    tasks map[string]*pb.Task // in-memory store (swap for DB later)
}

func NewTaskServer() *TaskServer {
    return &TaskServer{
        tasks: make(map[string]*pb.Task),
    }
}

func (s *TaskServer) CreateTask(
    ctx context.Context,
    req *pb.CreateTaskRequest,
) (*pb.CreateTaskResponse, error) {

    if req.Title == "" {
        return nil, status.Error(codes.InvalidArgument, "title is required")
    }

    task := &pb.Task{
        Id:          uuid.New().String(),
        Title:       req.Title,
        Description: req.Description,
        Done:        false,
        CreatedAt:   time.Now().Unix(),
    }

    s.mu.Lock()
    s.tasks[task.Id] = task
    s.mu.Unlock()

    return &pb.CreateTaskResponse{Task: task}, nil
}

func (s *TaskServer) GetTask(
    ctx context.Context,
    req *pb.GetTaskRequest,
) (*pb.GetTaskResponse, error) {

    s.mu.RLock()
    task, ok := s.tasks[req.Id]
    s.mu.RUnlock()

    if !ok {
        return nil, status.Errorf(codes.NotFound, "task %s not found", req.Id)
    }

    return &pb.GetTaskResponse{Task: task}, nil
}

func (s *TaskServer) ListTasks(
    ctx context.Context,
    req *pb.ListTasksRequest,
) (*pb.ListTasksResponse, error) {

    s.mu.RLock()
    defer s.mu.RUnlock()

    tasks := make([]*pb.Task, 0, len(s.tasks))
    for _, t := range s.tasks {
        tasks = append(tasks, t)
    }

    return &pb.ListTasksResponse{Tasks: tasks}, nil
}
func (s *TaskServer) DeleteTask(
    ctx context.Context,
    req *pb.DeleteTaskRequest,
) (*pb.DeleteTaskResponse, error) {

    s.mu.Lock()
    defer s.mu.Unlock()

    if _, ok := s.tasks[req.Id]; !ok {
        return nil, status.Errorf(codes.NotFound, "task %s not found", req.Id)
    }

    delete(s.tasks, req.Id)
    return &pb.DeleteTaskResponse{Success: true}, nil
}

