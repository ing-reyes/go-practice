package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// 1. Modelo (Equivalente a una interfaz)
type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateUserDTO struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateUserDTO struct {
	Name  *string `json:"name,omitempty"`
	Email *string `json:"email,omitempty"`
}

var (
	ErrUserNotFound = errors.New("Usuario no encontrado")
	ErrInvalidInput = errors.New("Datos inválidos")
	ErrNotAvailable = errors.New("Correo no disponible")
)

// 2. Puertos / Contrato
type UserStore interface {
	Create(dto CreateUserDTO) (User, error)
	GetAll() []User
	GetByID(id string) (User, error)
	GetByEmail(email string) (User, error)
	Update(id string, dto UpdateUserDTO) (User, error)
	Delete(id string) error
}

// 3. Implementacion en memoria segura ante concurrencia
type MemoryUserStore struct {
	mu     sync.RWMutex
	users  map[string]User
	nextID int
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{
		users:  make(map[string]User),
		nextID: 1,
	}
}

func (s *MemoryUserStore) Create(dto CreateUserDTO) (User, error) {
	if dto.Name == "" || dto.Email == "" {
		return User{}, ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Email == dto.Email {
			return User{}, ErrNotAvailable
		}
	}

	id := fmt.Sprintf("%d", s.nextID)
	s.nextID++

	user := User{
		ID:    id,
		Name:  dto.Name,
		Email: dto.Email,
	}
	s.users[id] = user
	return user, nil
}

func (s *MemoryUserStore) GetAll() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}

func (s *MemoryUserStore) GetByID(id string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *MemoryUserStore) GetByEmail(email string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}
	return User{}, ErrUserNotFound
}

func (s *MemoryUserStore) Update(id string, dto UpdateUserDTO) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[id]
	if !exists {
		return User{}, ErrUserNotFound
	}

	if dto.Name != nil {
		if *dto.Name == "" {
			return User{}, ErrInvalidInput
		}
		user.Name = *dto.Name
	}
	if dto.Email != nil {
		if *dto.Email == "" {
			return User{}, ErrInvalidInput
		}
		user.Email = *dto.Email
	}

	s.users[id] = user
	return user, nil
}

func (s *MemoryUserStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return ErrUserNotFound
	}
	delete(s.users, id)
	return nil
}

// 4. Controladores HTTP (Handlers)
type UserHandler struct {
	store UserStore
}

func NewUserHandler(store UserStore) *UserHandler {
	return &UserHandler{store: store}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var dto CreateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "JSON mal formado")
		return
	}

	user, err := h.store.Create(dto)
	if err != nil {
		if errors.Is(err, ErrInvalidInput) {
			writeError(w, http.StatusBadRequest, "name y email son obligatorios")
			return
		}
		if errors.Is(err, ErrNotAvailable) {
			writeError(w, http.StatusBadRequest, "email no disponible")
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.store.GetAll()
	writeJSON(w, http.StatusOK, users)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := h.store.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	user, err := h.store.GetByEmail(email)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var dto UpdateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		writeError(w, http.StatusBadRequest, "JSON mal formado")
		return
	}

	user, err := h.store.Update(id, dto)
	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "error interno")
		}
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.store.Delete(id); err != nil {
		if errors.Is(err, ErrUserNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "error interno")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// 5. Registro de rutas y arranque del servidor
func main() {
	store := NewMemoryUserStore()
	handler := NewUserHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users", handler.CreateUser)
	mux.HandleFunc("GET /users", handler.GetUsers)
	mux.HandleFunc("GET /users/{id}", handler.GetUserByID)
	mux.HandleFunc("GET /users/email/{email}", handler.GetUserByEmail)
	mux.HandleFunc("PATCH /users/{id}", handler.UpdateUser)
	mux.HandleFunc("DELETE /users/{id}", handler.DeleteUser)

	addr := ":8080"
	log.Printf("Servidor Go escuchando en http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
