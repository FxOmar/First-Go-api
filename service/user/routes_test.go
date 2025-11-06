package user

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/FxOmar/go-api-tt/types"
	"github.com/gorilla/mux"
)

type mockUserService struct{}

func (m *mockUserService) GetUserByEmail(email string) (*types.User, error) {
	return nil, nil
}

func (m *mockUserService) GetUserByID(id int) (*types.User, error) {
	return nil, nil
}

func (m *mockUserService) CreateUser(u types.User) error {
	return nil
}

func TestUserServiceHandlers(t *testing.T) {
	userService := &mockUserService{}
	handler := NewHandler(userService)

	t.Run("Should fail if the user payload is invalid", func(t *testing.T) {
		payload := types.RegisterUserPayload{
			FirstName: "user",
			LastName:  "123",
			Email:     "omar",
			Password:  "asd",
		}

		marshalled, _ := json.Marshal(payload)

		req, err := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(marshalled))

		if err != nil {
			t.Fatal(err)
		}

		rr := httptest.NewRecorder()
		router := mux.NewRouter()

		router.HandleFunc("/register", handler.handleRegister)
		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status code %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})
}
