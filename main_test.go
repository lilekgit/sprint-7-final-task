package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// TestCafeCount проверяет работу сервера при разных значениях параметра count
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// Вычисляем ожидаемое количество для count=100
	totalCafes := len(cafeList["moscow"])
	want100 := 100
	if totalCafes < 100 {
		want100 = totalCafes
	}

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: want100},
	}

	for _, tc := range requests {
		// Формируем URL с нужным count
		reqURL := fmt.Sprintf("/cafe?city=moscow&count=%d", tc.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqURL, nil)
		handler.ServeHTTP(response, req)

		// Используем require, чтобы прервать тест, если запрос не успешен
		require.Equal(t, http.StatusOK, response.Code, "Ошибка при выполнении запроса %s", reqURL)

		resStr := strings.TrimSpace(response.Body.String())
		var gotCount int

		// Если строка не пустая, разбиваем по запятой и считаем длину
		if resStr != "" {
			gotCount = len(strings.Split(resStr, ","))
		}

		// Используем assert для проверки корректности результата
		assert.Equal(t, tc.want, gotCount, "Неверное количество кафе для count=%d", tc.count)
	}
}

// TestCafeSearch проверяет результат поиска кафе по указанной подстроке
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		// Используем url.Values для корректного экранирования кириллицы в URL
		params := url.Values{}
		params.Add("city", "moscow")
		params.Add("search", tc.search)
		reqURL := "/cafe?" + params.Encode()

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", reqURL, nil)
		handler.ServeHTTP(response, req)

		// Используем require для проверки успешности запроса
		require.Equal(t, http.StatusOK, response.Code, "Ошибка при выполнении запроса")

		resStr := strings.TrimSpace(response.Body.String())
		var cafes []string

		if resStr != "" {
			cafes = strings.Split(resStr, ",")
		}

		// Проверяем количество найденных кафе
		assert.Equal(t, tc.wantCount, len(cafes), "Неверное количество найденных кафе для search=%s", tc.search)

		// Проверяем, что каждое название содержит искомую подстроку (без учета регистра)
		for _, cafe := range cafes {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(tc.search)),
				"Кафе '%s' не содержит поисковую строку '%s'", cafe, tc.search)
		}
	}
}
