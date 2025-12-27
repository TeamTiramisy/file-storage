package handler

import (
	"errors"
	"file-storage-service/internal/model"
	"file-storage-service/internal/request"
	"file-storage-service/internal/service"
	mock_service "file-storage-service/internal/service/mocks"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/assert/v2"
	"github.com/golang/mock/gomock"
)

func TestHandler_signUp(t *testing.T) {
	type mockBehavior func(s *mock_service.MockAuthorization, user model.User)

	testTable := []struct {
		name               string
		inputBody          string
		inputUser          model.User
		mockBehavior       mockBehavior
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:      "success",
			inputBody: `{"username":"test@mail.ru","password":"12345678","firstname":"test","lastname":"test","role":"USER"}`,
			inputUser: model.User{
				Username:  "test@mail.ru",
				Password:  "12345678",
				Firstname: "test",
				Lastname:  "test",
				Role:      "USER",
			},
			mockBehavior: func(s *mock_service.MockAuthorization, user model.User) {
				s.EXPECT().CreateUser(user).Return(model.User{
					Id:        1,
					Username:  "test@mail.ru",
					Firstname: "test",
					Lastname:  "test",
					Role:      "USER",
				}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `{"id":1,"username":"test@mail.ru","firstname":"test","lastname":"test","password":"","role":"USER"}`,
		},
		{
			name:      "empty fields",
			inputBody: `{"username":"test@mail.ru"}`,
			inputUser: model.User{
				Username: "test@mail.ru",
			},
			mockBehavior:       func(s *mock_service.MockAuthorization, user model.User) {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       `{"message":"Key: 'User.Firstname' Error:Field validation for 'Firstname' failed on the 'required' tag\nKey: 'User.Lastname' Error:Field validation for 'Lastname' failed on the 'required' tag\nKey: 'User.Password' Error:Field validation for 'Password' failed on the 'required' tag\nKey: 'User.Role' Error:Field validation for 'Role' failed on the 'required' tag"}`,
		},
		{
			name:      "service error",
			inputBody: `{"username":"test@mail.ru","password":"12345678","firstname":"test","lastname":"test","role":"USER"}`,
			inputUser: model.User{
				Username:  "test@mail.ru",
				Password:  "12345678",
				Firstname: "test",
				Lastname:  "test",
				Role:      "USER",
			},
			mockBehavior: func(s *mock_service.MockAuthorization, user model.User) {
				s.EXPECT().CreateUser(user).Return(model.User{}, errors.New("service error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       `{"message":"service error"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			c := gomock.NewController(t)
			defer c.Finish()

			auth := mock_service.NewMockAuthorization(c)
			testCase.mockBehavior(auth, testCase.inputUser)

			services := &service.Service{Authorization: auth}
			handler := NewHandler(services)

			r := gin.New()
			r.POST("/sign-up", handler.signUp)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/sign-up", strings.NewReader(testCase.inputBody))

			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatusCode, w.Code)
			assert.Equal(t, testCase.expectedBody, w.Body.String())
		})
	}
}

func TestHandler_signIn(t *testing.T) {
	type mockBehavior func(s *mock_service.MockAuthorization, login request.LoginRequest)

	testTable := []struct {
		name               string
		inputBody          string
		requestLogin       request.LoginRequest
		mockBehavior       mockBehavior
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:      "success",
			inputBody: `{"username":"test@mail.ru","password":"12345678"}`,
			requestLogin: request.LoginRequest{
				Username: "test@mail.ru",
				Password: "12345678",
			},
			mockBehavior: func(s *mock_service.MockAuthorization, login request.LoginRequest) {
				s.EXPECT().GenerateToken(login.Username, login.Password).Return("token", nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `{"token":"token"}`,
		},
		{
			name:      "empty fields",
			inputBody: `{"username":"test@mail.ru"}`,
			requestLogin: request.LoginRequest{
				Username: "test@mail.ru",
			},
			mockBehavior:       func(s *mock_service.MockAuthorization, login request.LoginRequest) {},
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       `{"message":"Key: 'LoginRequest.Password' Error:Field validation for 'Password' failed on the 'required' tag"}`,
		},
		{
			name:      "service error",
			inputBody: `{"username":"test@mail.ru","password":"12345678"}`,
			requestLogin: request.LoginRequest{
				Username: "test@mail.ru",
				Password: "12345678",
			},
			mockBehavior: func(s *mock_service.MockAuthorization, login request.LoginRequest) {
				s.EXPECT().GenerateToken(login.Username, login.Password).Return("", errors.New("service error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       `{"message":"service error"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			c := gomock.NewController(t)
			defer c.Finish()

			auth := mock_service.NewMockAuthorization(c)
			testCase.mockBehavior(auth, testCase.requestLogin)

			services := &service.Service{Authorization: auth}
			handler := NewHandler(services)

			r := gin.New()
			r.POST("/sign-in", handler.signIn)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/sign-in", strings.NewReader(testCase.inputBody))

			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatusCode, w.Code)
			assert.Equal(t, testCase.expectedBody, w.Body.String())
		})
	}
}
