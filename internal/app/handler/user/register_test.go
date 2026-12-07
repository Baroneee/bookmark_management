package user

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Baroneee/EBVN_Assignment_1/internal/app/model"
	userRepository "github.com/Baroneee/EBVN_Assignment_1/internal/app/repository/user"
	userService "github.com/Baroneee/EBVN_Assignment_1/internal/app/service/user"
	"github.com/gin-gonic/gin"
)

type registerServiceStub struct {
	result *model.User
	err    error
	calls  int
}

func (s *registerServiceStub) Register(context.Context, string, string, string, string) (*model.User, error) {
	s.calls++
	return s.result, s.err
}

var _ userService.Service = (*registerServiceStub)(nil)

func serveRegisterRequest(handler Handler, body string) *httptest.ResponseRecorder {
	router := gin.New()
	router.POST("/register", handler.Register)

	request := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func assertSuccessfulRegisterResponse(t *testing.T, recorder *httptest.ResponseRecorder, wantUserID string) {
	t.Helper()
	var response struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal success response: %v", err)
	}
	if response.Data.ID != wantUserID {
		t.Errorf("expected user ID %q, got %q", wantUserID, response.Data.ID)
	}
	if response.Message != "User registered successfully" {
		t.Errorf("unexpected success message %q", response.Message)
	}
	if strings.Contains(recorder.Body.String(), `"password"`) {
		t.Error("success response must not expose the password hash")
	}
}

func TestRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name        string
		body        string
		result      *model.User
		err         error
		wantStatus  int
		wantBody    string
		wantCalls   int
		wantSuccess bool
	}{
		{
			name:       "invalid JSON",
			body:       "{",
			wantStatus: http.StatusBadRequest,
			wantBody:   "Invalid Input",
		},
		{
			name:       "duplicate username",
			body:       `{"display_name":"Test User","username":"taken","password":"password123","email":"new@example.com"}`,
			err:        userRepository.ErrDuplicateUsername,
			wantStatus: http.StatusBadRequest,
			wantBody:   "username already exists",
			wantCalls:  1,
		},
		{
			name:       "duplicate email",
			body:       `{"display_name":"Test User","username":"newuser","password":"password123","email":"taken@example.com"}`,
			err:        userRepository.ErrDuplicateEmail,
			wantStatus: http.StatusBadRequest,
			wantBody:   "email already exists",
			wantCalls:  1,
		},
		{
			name:       "internal service error",
			body:       `{"display_name":"Test User","username":"newuser","password":"password123","email":"new@example.com"}`,
			err:        errors.New("database unavailable"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   "Internal Server Error",
			wantCalls:  1,
		},
		{
			name: "successful registration",
			body: `{"display_name":"Test User","username":"newuser","password":"password123","email":"new@example.com"}`,
			result: &model.User{
				ID:          "user-id",
				DisplayName: "Test User",
				Username:    "newuser",
				Email:       "new@example.com",
				Password:    "sensitive-hash",
			},
			wantStatus:  http.StatusOK,
			wantBody:    "User registered successfully",
			wantCalls:   1,
			wantSuccess: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service := &registerServiceStub{result: testCase.result, err: testCase.err}
			recorder := serveRegisterRequest(NewHandler(service), testCase.body)

			if recorder.Code != testCase.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", testCase.wantStatus, recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), testCase.wantBody) {
				t.Errorf("expected response body to contain %q, got %s", testCase.wantBody, recorder.Body.String())
			}
			if service.calls != testCase.wantCalls {
				t.Errorf("expected service to be called %d times, got %d", testCase.wantCalls, service.calls)
			}

			if testCase.wantSuccess {
				assertSuccessfulRegisterResponse(t, recorder, testCase.result.ID)
			}
		})
	}
}
