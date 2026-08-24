package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHomePage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/home", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(homePage)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("homePage returned wrong status code: got %v, want %v",
			rr.Code, http.StatusOK)
	}

	expectedContentType := "text/html; charset=utf-8"

	if contentType := rr.Header().Get("Content-Type"); contentType != expectedContentType {
		t.Errorf("homePage returned wrong content type: got %v, want %v",
			contentType, expectedContentType)
	}
}

func TestCoursePage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/courses", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(coursePage)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("coursePage returned wrong status code: got %v, want %v",
			rr.Code, http.StatusOK)
	}
}

func TestAboutPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/about", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(aboutPage)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("aboutPage returned wrong status code: got %v, want %v",
			rr.Code, http.StatusOK)
	}
}

func TestContactPage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/contact", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(contactPage)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("contactPage returned wrong status code: got %v, want %v",
			rr.Code, http.StatusOK)
	}
}
