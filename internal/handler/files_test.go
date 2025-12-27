package handler

import (
	"errors"
	"file-storage-service/internal/model"
	"file-storage-service/internal/service"
	mock_service "file-storage-service/internal/service/mocks"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/assert/v2"
	"github.com/golang/mock/gomock"
)

func TestHandler_getAll(t *testing.T) {
	type mockBehavior func(s *mock_service.MockFiles)

	testTable := []struct {
		name               string
		mockBehavior       mockBehavior
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name: "success",
			mockBehavior: func(s *mock_service.MockFiles) {
				s.EXPECT().GetAll().Return([]model.File{
					{
						Id:          1,
						UserId:      1,
						ContentType: "image/png",
						Filename:    "file1.txt",
						Size:        1024,
						CreatedAt:   time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC),
						Url:         "http://localhost/files/file1.txt",
					},
					{
						Id:          2,
						UserId:      1,
						ContentType: "image/jpeg",
						Filename:    "image1.png",
						Size:        2048,
						CreatedAt:   time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC),
						Url:         "http://localhost/files/image1.png",
					},
				}, nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `[{"id":1,"userId":1,"contentType":"image/png","name":"file1.txt","size":1024,"createdAt":"2025-12-27T00:00:00Z","url":"http://localhost/files/file1.txt"},{"id":2,"userId":1,"contentType":"image/jpeg","name":"image1.png","size":2048,"createdAt":"2025-12-27T00:00:00Z","url":"http://localhost/files/image1.png"}]`,
		},

		{
			name: "service error",
			mockBehavior: func(s *mock_service.MockFiles) {
				s.EXPECT().GetAll().Return(nil, errors.New("service error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       `{"message":"service error"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			c := gomock.NewController(t)
			defer c.Finish()

			filesMock := mock_service.NewMockFiles(c)
			testCase.mockBehavior(filesMock)

			services := &service.Service{Files: filesMock}
			handler := NewHandler(services)

			r := gin.New()
			r.GET("/files/all", handler.getAll)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/files/all", nil)

			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatusCode, w.Code)
			assert.Equal(t, testCase.expectedBody, w.Body.String())
		})
	}
}

func TestHandler_deleteFile(t *testing.T) {
	type mockBehavior func(s *mock_service.MockFiles, fileId int)

	testTable := []struct {
		name               string
		fileId             string
		mockBehavior       mockBehavior
		expectedStatusCode int
		expectedBody       string
	}{
		{
			name:   "success",
			fileId: "1",
			mockBehavior: func(s *mock_service.MockFiles, fileId int) {
				s.EXPECT().Delete(gomock.Any(), fileId).Return(nil)
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       `{"status":"ok"}`,
		},
		{
			name:               "invalid id",
			fileId:             "abc",
			expectedStatusCode: http.StatusBadRequest,
			expectedBody:       `{"message":"invalid id"}`,
		},
		{
			name:   "service error",
			fileId: "1",
			mockBehavior: func(s *mock_service.MockFiles, fileId int) {
				s.EXPECT().Delete(gomock.Any(), fileId).Return(errors.New("service error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       `{"message":"service error"}`,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			c := gomock.NewController(t)
			defer c.Finish()

			filesMock := mock_service.NewMockFiles(c)
			fileIDInt, _ := strconv.Atoi(testCase.fileId)

			if testCase.mockBehavior != nil {
				testCase.mockBehavior(filesMock, fileIDInt)
			}

			services := &service.Service{Files: filesMock}
			handler := NewHandler(services)

			r := gin.New()
			r.DELETE("/files/:id", handler.deleteFile)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodDelete, "/files/"+testCase.fileId, nil)

			r.ServeHTTP(w, req)

			assert.Equal(t, testCase.expectedStatusCode, w.Code)
			assert.Equal(t, testCase.expectedBody, w.Body.String())
		})
	}
}
