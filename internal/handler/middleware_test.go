package handler

import (
	"errors"
	"file-storage-service/internal/model"
	"file-storage-service/internal/service"
	mock_service "file-storage-service/internal/service/mocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/assert/v2"
	"github.com/golang/mock/gomock"
)

func TestHandler_userIdentity(t *testing.T) {
	type mockBehavior func(s *mock_service.MockAuthorization, token string)

	testTable := []struct {
		name             string
		headerName       string
		headerValue      string
		token            string
		mockBehavior     mockBehavior
		expectedStatus   int
		expectedResponse string
	}{
		{
			name:        "success",
			headerName:  "Authorization",
			headerValue: "Bearer token",
			token:       "token",
			mockBehavior: func(s *mock_service.MockAuthorization, token string) {
				s.EXPECT().ParseToken(token).Return(model.User{Id: 1, Role: "USER"}, nil)
			},
			expectedStatus:   http.StatusOK,
			expectedResponse: `{"id":1,"role":"USER"}`,
		},
		{
			name:             "no header",
			headerName:       "",
			mockBehavior:     func(s *mock_service.MockAuthorization, token string) {},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"Unauthorized"}`,
		},
		{
			name:             "invalid bearer",
			headerName:       "Authorization",
			headerValue:      "Beaer token",
			token:            "token",
			mockBehavior:     func(s *mock_service.MockAuthorization, token string) {},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"invalid auth header"}`,
		},
		{
			name:             "invalid token",
			headerName:       "Authorization",
			headerValue:      "Beaer ",
			token:            "token",
			mockBehavior:     func(s *mock_service.MockAuthorization, token string) {},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"invalid auth header"}`,
		},
		{
			name:        "service error",
			headerName:  "Authorization",
			headerValue: "Bearer token",
			token:       "token",
			mockBehavior: func(s *mock_service.MockAuthorization, token string) {
				s.EXPECT().ParseToken(token).Return(model.User{}, errors.New("service error"))
			},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"service error"}`,
		},
	}
	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			c := gomock.NewController(t)
			defer c.Finish()

			auth := mock_service.NewMockAuthorization(c)
			testCase.mockBehavior(auth, testCase.token)

			services := &service.Service{Authorization: auth}
			handler := NewHandler(services)

			r := gin.New()
			r.POST("/protected", handler.userIdentity, func(c *gin.Context) {
				id, _ := c.Get(idName)
				role, _ := c.Get(roleName)

				c.JSON(http.StatusOK, gin.H{"id": id, "role": role})
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/protected", nil)
			req.Header.Add(testCase.headerName, testCase.headerValue)

			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatus, w.Code)
			assert.Equal(t, testCase.expectedResponse, w.Body.String())
		})
	}
}

func TestHandler_roleMiddleware(t *testing.T) {
	testTable := []struct {
		name             string
		contextRole      interface{}
		middlewareRoles  []string
		expectedStatus   int
		expectedResponse string
	}{
		{
			name:             "success",
			contextRole:      "ADMIN",
			middlewareRoles:  []string{"ADMIN", "USER"},
			expectedStatus:   http.StatusOK,
			expectedResponse: "",
		},
		{
			name:             "forbidden role",
			contextRole:      "USER",
			middlewareRoles:  []string{"ADMIN"},
			expectedStatus:   http.StatusForbidden,
			expectedResponse: `{"message":"Forbidden"}`,
		},
		{
			name:             "role not set",
			contextRole:      nil,
			middlewareRoles:  []string{"ADMIN"},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"Unauthorized"}`,
		},
		{
			name:             "role wrong type",
			contextRole:      123,
			middlewareRoles:  []string{"ADMIN"},
			expectedStatus:   http.StatusUnauthorized,
			expectedResponse: `{"message":"Unauthorized"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			r := gin.New()
			h := &Handler{}

			r.POST("/protected", func(c *gin.Context) {
				if testCase.contextRole != nil {
					c.Set(roleName, testCase.contextRole)
				}
			}, h.roleMiddleware(testCase.middlewareRoles...), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"ok": true})
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest("POST", "/protected", nil)
			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatus, w.Code)
			if testCase.expectedResponse != "" {
				assert.Equal(t, testCase.expectedResponse, w.Body.String())
			}
		})
	}
}

func TestHandler_getUserId(t *testing.T) {
	testTable := []struct {
		name         string
		contextId    interface{}
		expectedId   int
		errorMessage string
	}{
		{
			name:       "success",
			contextId:  42,
			expectedId: 42,
		},
		{
			name:         "id missing",
			contextId:    nil,
			expectedId:   0,
			errorMessage: "Unauthorized",
		},
		{
			name:         "id incorrect type",
			contextId:    "1",
			expectedId:   0,
			errorMessage: "Unauthorized",
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			if testCase.contextId != nil {
				c.Set(idName, testCase.contextId)
			}

			id, err := getUserId(c)

			assert.Equal(t, testCase.expectedId, id)
			if err != nil {
				assert.Equal(t, testCase.errorMessage, err.Error())
			}

		})
	}
}
