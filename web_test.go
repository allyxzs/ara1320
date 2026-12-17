package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara1320" || health["porta"] != float64(13200) {
		t.Fatalf("health = %v", health)
	}

	resp, _ = http.Get(srv.URL + "/api/demo?lang=pt")
	var demo Result
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if demo.Total != 8 || len(demo.Items) != 5 {
		t.Fatalf("demo = %+v", demo)
	}

	resp, _ = http.Post(srv.URL+"/api/curate", "application/json",
		strings.NewReader(`[{"title":"A","year":1900,"technique":"tintype","condition":3,"context":3}]`))
	var one Result
	_ = json.NewDecoder(resp.Body).Decode(&one)
	resp.Body.Close()
	if one.Total != 1 {
		t.Fatalf("curate = %+v", one)
	}

	resp, _ = http.Post(srv.URL+"/api/curate", "application/json", strings.NewReader("[]"))
	if resp.StatusCode != 400 {
		t.Fatalf("bad body status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Get(srv.URL + "/nope")
	if resp.StatusCode != 404 {
		t.Fatalf("404 status = %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 200000)
	n, _ := resp.Body.Read(buf)
	resp.Body.Close()
	if !strings.Contains(string(buf[:n]), "Antique Photography Curator") {
		t.Fatal("home missing title")
	}
}
