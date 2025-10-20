package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	pb "grpc_testing/proto/user"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedUserServiceServer
	mu     sync.Mutex
	users  map[int32]*pb.GetUserResponse
	nextID int32
}

func newServer() *server {
	return &server{
		users: map[int32]*pb.GetUserResponse{
			1: {Id: 1, Name: "Juan Pérez", Email: "juan@example.com", Role: "admin"},
			2: {Id: 2, Name: "María García", Email: "maria@example.com", Role: "user"},
			3: {Id: 3, Name: "Carlos López", Email: "carlos@example.com", Role: "user"},
		},
		nextID: 4,
	}
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	log.Printf("[gRPC] GetUser llamado - ID: %d", req.Id)

	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[req.Id]
	if !exists {
		log.Printf("[gRPC] Usuario no encontrado - ID: %d", req.Id)
		return nil, fmt.Errorf("usuario no encontrado: %d", req.Id)
	}

	log.Printf("[gRPC] Usuario encontrado - %s (%s)", user.Name, user.Email)
	return user, nil
}

func (s *server) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	log.Printf("[gRPC] ListUsers llamado - Limit: %d, Offset: %d", req.Limit, req.Offset)

	s.mu.Lock()
	defer s.mu.Unlock()

	var userList []*pb.GetUserResponse
	count := int32(0)
	skipped := int32(0)

	for _, user := range s.users {
		if skipped < req.Offset {
			skipped++
			continue
		}

		if req.Limit > 0 && count >= req.Limit {
			break
		}

		userList = append(userList, user)
		count++
	}

	log.Printf("[gRPC] Devolviendo %d usuarios (total: %d)", len(userList), len(s.users))
	return &pb.ListUsersResponse{
		Users: userList,
		Total: int32(len(s.users)),
	}, nil
}

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	log.Printf("[gRPC] CreateUser llamado - Name: %s, Email: %s", req.Name, req.Email)

	s.mu.Lock()
	defer s.mu.Unlock()

	if req.Name == "" || req.Email == "" {
		return &pb.CreateUserResponse{
			Success: false,
			Message: "nombre y email son requeridos",
		}, nil
	}

	newUser := &pb.GetUserResponse{
		Id:    s.nextID,
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	}

	if newUser.Role == "" {
		newUser.Role = "user"
	}

	s.users[s.nextID] = newUser
	s.nextID++

	log.Printf("[gRPC] Usuario creado exitosamente - ID: %d", newUser.Id)

	return &pb.CreateUserResponse{
		Id:      newUser.Id,
		Name:    newUser.Name,
		Email:   newUser.Email,
		Role:    newUser.Role,
		Success: true,
		Message: "usuario creado exitosamente",
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Error al escuchar: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, newServer())

	log.Println("=========================================")
	log.Println("Microservicio B (gRPC Server)")
	log.Println("Escuchando en: :50051")
	log.Println("=========================================")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Error al servir: %v", err)
	}
}
