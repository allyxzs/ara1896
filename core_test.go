package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDemoTotals(t *testing.T) {
	s, err := Analyze(DemoRoutes(), 6.0, 12)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 6 || s.TotalKm != 8630 || s.Longest != "Transamazônica" {
		t.Fatalf("unexpected summary %+v", s)
	}
	if math.Abs(s.FuelLiters-8630.0/12) > 0.01 {
		t.Fatalf("fuel liters %v", s.FuelLiters)
	}
	if len(s.RegionTotals) != 4 || s.RegionTotals[0].Region != "Norte" {
		t.Fatalf("region totals %+v", s.RegionTotals)
	}
}
func TestPaceBands(t *testing.T) {
	if Pace(230) != "relaxed" || Pace(390) != "balanced" || Pace(700) != "intense" {
		t.Fatal("pace bands wrong")
	}
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(nil, 6, 12); err == nil {
		t.Fatal("empty routes should fail")
	}
	if _, err := Analyze([]Route{{Name: "X", Km: 0, Days: 1}}, 6, 12); err == nil {
		t.Fatal("km=0 should fail")
	}
}
func TestHealthAndDemo(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/demo"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 {
			t.Fatalf("%s -> %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if !strings.Contains(rec.Body.String(), "\"porta\":18960") {
		t.Fatalf("health body %s", rec.Body.String())
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, needle := range []string{"data-lang=\"en\"", "data-lang=\"pt\"", "data-lang=\"es\"",
		"ara1896-lang", "Brazil Road Trip Atlas", "Atlas de Viagens", "Atlas de Viajes"} {
		if !strings.Contains(pageHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
}
func TestReadmesLink(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("%s does not link translations", f)
		}
	}
}
