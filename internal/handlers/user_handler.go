package handlers

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ashishnagargoje0/grpc-kafka-microservice/internal/kafka"
	"github.com/ashishnagargoje0/grpc-kafka-microservice/internal/models"
	pb "github.com/ashishnagargoje0/grpc-kafka-microservice/pkg/pb/user"
)



type UserHandler struct {
	pb.UnimplementedUserServiceServer
	users    map[string]*models.User
	mu       sync.RWMutex
	producer *kafka.Producer
}

func NewUserHandler(producer *kafka.Producer) *UserHandler {
	return &UserHandler{
		users:    make(map[string]*models.User),
		producer: producer,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	if req.Name == "" || req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "name and email are required")
	}

	user := &models.User{
		ID:        uuid.New().String(),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	h.mu.Lock()
	h.users[user.ID] = user
	h.mu.Unlock()

	// Publish event to Kafka
	event := models.UserEvent{
		Type:      models.UserCreated,
		User:      *user,
		Timestamp: time.Now(),
	}
	
	if err := h.producer.PublishUserEvent(event); err != nil {
		// Log error but don't fail the request
		// In production, you might want to implement retry logic
	}

	return &pb.CreateUserResponse{
		User: &pb.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
			UpdatedAt: user.UpdatedAt.Unix(),
		},
		Message: "User created successfully",
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	h.mu.RLock()
	user, exists := h.users[req.Id]
	h.mu.RUnlock()

	if !exists {
		return nil, status.Error(codes.NotFound, "user not found")
	}

	return &pb.GetUserResponse{
		User: &pb.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
			UpdatedAt: user.UpdatedAt.Unix(),
		},
	}, nil
}

func (h *UserHandler) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var users []*pb.User
	for _, user := range h.users {
		users = append(users, &pb.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
			UpdatedAt: user.UpdatedAt.Unix(),
		})
	}

	return &pb.ListUsersResponse{
		Users: users,
		Total: int32(len(users)),
	}, nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	h.mu.Lock()
	user, exists := h.users[req.Id]
	if !exists {
		h.mu.Unlock()
		return nil, status.Error(codes.NotFound, "user not found")
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	user.UpdatedAt = time.Now()
	h.mu.Unlock()

	// Publish event to Kafka
	event := models.UserEvent{
		Type:      models.UserUpdated,
		User:      *user,
		Timestamp: time.Now(),
	}
	
	if err := h.producer.PublishUserEvent(event); err != nil {
		// Log error but don't fail the request
	}

	return &pb.UpdateUserResponse{
		User: &pb.User{
			Id:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Unix(),
			UpdatedAt: user.UpdatedAt.Unix(),
		},
		Message: "User updated successfully",
	}, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "user ID is required")
	}

	h.mu.Lock()
	user, exists := h.users[req.Id]
	if !exists {
		h.mu.Unlock()
		return nil, status.Error(codes.NotFound, "user not found")
	}
	delete(h.users, req.Id)
	h.mu.Unlock()

	// Publish event to Kafka
	event := models.UserEvent{
		Type:      models.UserDeleted,
		User:      *user,
		Timestamp: time.Now(),
	}
	
	if err := h.producer.PublishUserEvent(event); err != nil {
		// Log error but don't fail the request
	}

	return &pb.DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}