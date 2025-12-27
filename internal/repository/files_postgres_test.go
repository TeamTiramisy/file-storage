package repository

import (
	"errors"
	"file-storage-service/internal/model"
	"log"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	sqlmock "github.com/zhashkevych/go-sqlxmock"
)

func TestFilesPostgres_Create(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	r := NewFilesPostgresRepository(db)

	type mockBehavior func(file model.File, url string)

	testTable := []struct {
		name         string
		file         model.File
		mockBehavior mockBehavior
		url          string
		wantError    bool
	}{
		{
			name: "success",
			file: model.File{
				UserId:      1,
				Filename:    "test",
				Url:         "http://test.com",
				Size:        1024,
				ContentType: "image/png",
				CreatedAt:   time.Now(),
			},
			mockBehavior: func(file model.File, url string) {
				rows := sqlmock.NewRows([]string{"url"}).AddRow(url)
				mock.ExpectQuery("INSERT INTO files").
					WithArgs(file.UserId, file.Filename, file.Url, file.Size, file.ContentType, file.CreatedAt).
					WillReturnRows(rows)
			},
			url: "http://test.com",
		},
		{
			name: "empty fields",
			file: model.File{
				UserId:   1,
				Filename: "test",
			},
			mockBehavior: func(file model.File, url string) {
				rows := sqlmock.NewRows([]string{"url"}).RowError(1, errors.New("error"))
				mock.ExpectQuery("INSERT INTO files").
					WithArgs(file.UserId, file.Filename).
					WillReturnRows(rows)
			},
			wantError: true,
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			testCase.mockBehavior(testCase.file, testCase.url)
			got, err := r.Create(testCase.file)

			if testCase.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, testCase.url, got)
			}
		})
	}

}

func TestFilesPostgres_GetAll(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	r := NewFilesPostgresRepository(db)

	type mockBehavior func()

	testTable := []struct {
		name         string
		files        []model.File
		mockBehavior mockBehavior
		wantError    bool
	}{
		{
			name: "error",
			mockBehavior: func() {
				mock.ExpectQuery("SELECT id, user_id, filename, url, size, content_type, created_at FROM files").
					WillReturnError(errors.New("error"))
			},
			wantError: true,
		},
		{
			name: "success",
			files: []model.File{
				{
					Id:          1,
					UserId:      1,
					Filename:    "test",
					Url:         "http://test.com",
					Size:        1024,
					ContentType: "image/png",
					CreatedAt:   time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC),
				},
				{
					Id:          2,
					UserId:      1,
					Filename:    "test",
					Url:         "http://test.com",
					Size:        1024,
					ContentType: "image/png",
					CreatedAt:   time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC),
				},
			},
			mockBehavior: func() {
				rows := sqlmock.NewRows([]string{"id", "user_id", "filename", "url", "size", "content_type", "created_at"}).
					AddRow(1, 1, "test", "http://test.com", 1024, "image/png", time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC)).
					AddRow(2, 1, "test", "http://test.com", 1024, "image/png", time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC))
				mock.ExpectQuery("SELECT id, user_id, filename, url, size, content_type, created_at FROM files").
					WillReturnRows(rows)
			},
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			testCase.mockBehavior()
			got, err := r.GetAll()

			if testCase.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, testCase.files, got)
			}
		})
	}

}

func TestFilesPostgres_GetById(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	r := NewFilesPostgresRepository(db)

	type mockBehavior func(id int)

	testTable := []struct {
		name         string
		id           int
		file         model.File
		mockBehavior mockBehavior
		wantError    bool
	}{
		{
			name: "error",
			id:   1,
			mockBehavior: func(id int) {
				mock.ExpectQuery("SELECT id, user_id, filename, url, size, content_type, created_at FROM files WHERE id = \\$1").
					WillReturnError(errors.New("error"))
			},
			wantError: true,
		},
		{
			name: "success",
			id:   1,
			file: model.File{
				Id:          1,
				UserId:      1,
				Filename:    "test",
				Url:         "http://test.com",
				Size:        1024,
				ContentType: "image/png",
				CreatedAt:   time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC),
			},
			mockBehavior: func(id int) {
				row := sqlmock.NewRows([]string{"id", "user_id", "filename", "url", "size", "content_type", "created_at"}).
					AddRow(1, 1, "test", "http://test.com", 1024, "image/png", time.Date(2025, 12, 27, 0, 0, 0, 0, time.UTC))
				mock.ExpectQuery("SELECT id, user_id, filename, url, size, content_type, created_at FROM files WHERE id = \\$1").
					WithArgs(id).
					WillReturnRows(row)
			},
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			testCase.mockBehavior(testCase.id)
			got, err := r.GetById(testCase.id)

			if testCase.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, testCase.file, got)
			}
		})
	}

}

func TestFilesPostgres_Delete(t *testing.T) {
	db, mock, err := sqlmock.Newx()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	r := NewFilesPostgresRepository(db)

	type mockBehavior func(id int)

	testTable := []struct {
		name         string
		id           int
		mockBehavior mockBehavior
		wantError    bool
	}{
		{
			name: "error",
			id:   1,
			mockBehavior: func(id int) {
				mock.ExpectExec("DELETE FROM files WHERE id = \\$1").
					WillReturnError(errors.New("error"))
			},
			wantError: true,
		},
		{
			name: "success",
			id:   1,
			mockBehavior: func(id int) {
				mock.ExpectExec("DELETE FROM files WHERE id = \\$1").
					WithArgs(id).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
		},
	}

	for _, testCase := range testTable {
		t.Run(testCase.name, func(t *testing.T) {
			testCase.mockBehavior(testCase.id)
			err := r.Delete(testCase.id)

			if testCase.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}

}
