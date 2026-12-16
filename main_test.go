package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeBadRequest(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
		{"/cafe?city=tula&count=-1", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	city := "moscow"

	testCases := []struct {
		count     int
		wantCount int
	}{
		{count: 0, wantCount: 0},
		{count: 1, wantCount: 1},
		{count: 2, wantCount: 2},
		{count: 100, wantCount: min(len(cafeList[city]), 100)},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, tc := range testCases {
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&count=%d", city, tc.count), nil)
		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		count := 0
		if body != "" {
			count = strings.Count(body, ",") + 1
		}

		assert.Equal(t, tc.wantCount, count)
	}
}

func TestCafeSearch(t *testing.T) {
	city := "moscow"

	testCases := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "вилка", wantCount: 1},
		{search: "кофе", wantCount: 2},
		{search: "", wantCount: len(cafeList[city])},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, tc := range testCases {
		response := httptest.NewRecorder()
		request := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=%s&search=%s", city, tc.search), nil)
		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		cafes := []string{}
		if body != "" {
			cafes = strings.Split(body, ",")
		}

		require.Equal(t, tc.wantCount, len(cafes))

		for _, cafe := range cafes {
			contains := strings.Contains(strings.ToLower(cafe), strings.ToLower(tc.search))
			assert.True(t, contains)
		}
	}
}
