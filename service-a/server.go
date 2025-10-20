package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	pb "grpc_testing/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var grpcClient pb.UserServiceClient

type UserResponse struct {
	ID    int32  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UsersListResponse struct {
	Users []UserResponse `json:"users"`
	Total int32          `json:"total"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "ID inválido",
		})
		return
	}

	log.Printf("[REST API] GET /api/users/%d", id)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := grpcClient.GetUser(ctx, &pb.GetUserRequest{Id: int32(id)})
	if err != nil {
		log.Printf("[REST API] Error gRPC: %v", err)
		sendJSON(w, http.StatusNotFound, APIResponse{
			Success: false,
			Message: "Usuario no encontrado",
		})
		return
	}

	userResp := UserResponse{
		ID:    user.Id,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    userResp,
	})
}

func listUsersHandler(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := int32(10)
	offset := int32(0)

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = int32(l)
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil {
			offset = int32(o)
		}
	}

	log.Printf("[REST API] GET /api/users?limit=%d&offset=%d", limit, offset)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	users, err := grpcClient.ListUsers(ctx, &pb.ListUsersRequest{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		log.Printf("[REST API] Error gRPC: %v", err)
		sendJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: "Error al obtener usuarios",
		})
		return
	}

	var usersList []UserResponse
	for _, u := range users.Users {
		usersList = append(usersList, UserResponse{
			ID:    u.Id,
			Name:  u.Name,
			Email: u.Email,
			Role:  u.Role,
		})
	}

	sendJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data: UsersListResponse{
			Users: usersList,
			Total: users.Total,
		},
	})
}

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "Método no permitido",
		})
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: "JSON inválido",
		})
		return
	}

	log.Printf("[REST API] POST /api/users - Name: %s, Email: %s", req.Name, req.Email)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := grpcClient.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	})
	if err != nil {
		log.Printf("[REST API] Error gRPC: %v", err)
		sendJSON(w, http.StatusInternalServerError, APIResponse{
			Success: false,
			Message: "Error al crear usuario",
		})
		return
	}

	if !resp.Success {
		sendJSON(w, http.StatusBadRequest, APIResponse{
			Success: false,
			Message: resp.Message,
		})
		return
	}

	userResp := UserResponse{
		ID:    resp.Id,
		Name:  resp.Name,
		Email: resp.Email,
		Role:  resp.Role,
	}

	sendJSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Message: resp.Message,
		Data:    userResp,
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	sendJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "microservicio-a",
	})
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func main() {
	conn, err := grpc.NewClient(
		"localhost:50051", //aqui podria poner la ip del microservicio
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("No se pudo conectar al servicio gRPC: %v", err)
	}
	defer conn.Close()

	grpcClient = pb.NewUserServiceClient(conn)
	log.Println("Conectado al Microservicio B (gRPC) en localhost:50051")

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("GET /api/users/{id}", getUserHandler)
	mux.HandleFunc("GET /api/users", listUsersHandler)
	mux.HandleFunc("POST /api/users", createUserHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Println("=========================================")
	log.Println("Microservicio A (REST API)")
	log.Println("Escuchando en: http://localhost:8080")
	log.Println("Endpoints disponibles:")
	log.Println("  GET  /health")
	log.Println("  GET  /api/users")
	log.Println("  GET  /api/users/:id")
	log.Println("  POST /api/users")
	log.Println("=========================================")

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Error al iniciar servidor: %v", err)
	}
}
