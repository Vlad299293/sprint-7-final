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
		resp := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(resp, req)

		assert.Equal(t, v.status, resp.Code)
		assert.Equal(t, v.message, strings.TrimSpace(resp.Body.String()))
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
		resp := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(resp, req)

		assert.Equal(t, http.StatusOK, resp.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	ttlCount := len(cafeList["moscow"])

	proverki := []struct {
		count   int
		predict int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, ttlCount)},
	}

	for _, p := range proverki {
		t.Run(fmt.Sprintf("count=%d", p.count), func(t *testing.T) {
			zapr := fmt.Sprintf("/cafe?city=moscow&count=%d", p.count)
			resp := httptest.NewRecorder()
			req := httptest.NewRequest("GET", zapr, nil)
			handler.ServeHTTP(resp, req)

			require.Equal(t, http.StatusOK, resp.Code)

			telo := strings.TrimSpace(resp.Body.String())
			var polucheno int
			if telo == "" {
				polucheno = 0
			} else {
				polucheno = len(strings.Split(telo, ","))
			}
			assert.Equal(t, p.predict, polucheno)
		})
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	proverki := []struct {
		poisk   string
		predict int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, p := range proverki {
		t.Run("search="+p.poisk, func(t *testing.T) {
			zapr := fmt.Sprintf("/cafe?city=moscow&search=%s", p.poisk)
			resp := httptest.NewRecorder()
			req := httptest.NewRequest("GET", zapr, nil)
			handler.ServeHTTP(resp, req)

			require.Equal(t, http.StatusOK, resp.Code)

			telo := strings.TrimSpace(resp.Body.String())
			var slc []string
			if telo == "" {
				slc = []string{}
			} else {
				slc = strings.Split(telo, ",")
			}

			assert.Equal(t, p.predict, len(slc))

			for _, cafe := range slc {
				assert.True(t,
					strings.Contains(strings.ToLower(cafe), strings.ToLower(p.poisk)),
					"кафе %q не содержит %q", cafe, p.poisk,
				)
			}
		})
	}
}
