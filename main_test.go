package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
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
	requests := []struct {
		count int
		want  int
	}{
		{0, 0}, {1, 1}, {2, 2}, {100, min(100, len(cafeList["moscow"]))},
	}

	for _, i := range requests {
		req := httptest.NewRequest(http.MethodGet, "/cafe?city=moscow&count="+strconv.Itoa(i.count), nil)
		rr := httptest.NewRecorder()
		http.HandlerFunc(mainHandle).ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)
		body := rr.Body.String()
		got := 0
		if body == "" {
			got = 0
		} else {
			got = len(strings.Split(body, ","))
		}
		assert.Equal(t, i.want, got)
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0}, {"кофе", 2}, {"вилка", 1},
	}

	for _, i := range requests {
		req := httptest.NewRequest(http.MethodGet, "/cafe?city=moscow&search="+i.search, nil)
		rr := httptest.NewRecorder()
		http.HandlerFunc(mainHandle).ServeHTTP(rr, req)
		require.Equal(t, http.StatusOK, rr.Code)
		body := rr.Body.String()
		cafes := strings.Split(body, ",")
		got := 0
		if body != "" {
			for _, cafe := range cafes {
				assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(i.search)))
				if len(cafe) != 0 {
					got++
				}
			}
		}

		assert.Equal(t, i.wantCount, got)
	}
}
