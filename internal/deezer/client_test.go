package deezer

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearchOK(t *testing.T) {
	var gotQuery, gotLimit, gotUA string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("path = %q, quiero /search", r.URL.Path)
		}
		gotQuery = r.URL.Query().Get("q")
		gotLimit = r.URL.Query().Get("limit")
		gotUA = r.Header.Get("User-Agent")
		io.WriteString(w, `{"data":[{
			"id": 1,
			"title": "One More Time",
			"duration": 320,
			"rank": 912345,
			"link": "https://www.deezer.com/track/1",
			"artist": {"name": "Daft Punk"},
			"album": {"title": "Discovery"}
		}],"total":1}`)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client(), UserAgent: "dezz-test"}
	tracks, err := c.Search(context.Background(), "  daft punk  ", 5)
	if err != nil {
		t.Fatalf("Search devolvió error: %v", err)
	}
	if gotQuery != "daft punk" {
		t.Errorf("q = %q, quiero %q", gotQuery, "daft punk")
	}
	if gotLimit != "5" {
		t.Errorf("limit = %q, quiero 5", gotLimit)
	}
	if gotUA != "dezz-test" {
		t.Errorf("User-Agent = %q", gotUA)
	}
	if len(tracks) != 1 {
		t.Fatalf("len(tracks) = %d, quiero 1", len(tracks))
	}
	tr := tracks[0]
	if tr.Title != "One More Time" || tr.Artist.Name != "Daft Punk" || tr.Album.Title != "Discovery" {
		t.Errorf("track inesperado: %+v", tr)
	}
	if tr.Duration != 320 || tr.Rank != 912345 || tr.Link != "https://www.deezer.com/track/1" {
		t.Errorf("datos inesperados: %+v", tr)
	}
}

func TestSearchAPIErrorPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"error":{"type":"Exception","message":"Invalid query","code":4}}`)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
	if _, err := c.Search(context.Background(), "x", 1); err == nil {
		t.Fatal("esperaba error, obtuve nil")
	} else if err.Error() != "deezer: Invalid query" {
		t.Errorf("error = %q", err.Error())
	}
}

func TestSearchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTPClient: srv.Client()}
	if _, err := c.Search(context.Background(), "x", 1); err == nil {
		t.Fatal("esperaba error HTTP, obtuve nil")
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	c := &Client{}
	if _, err := c.Search(context.Background(), "   ", 1); err == nil {
		t.Fatal("esperaba error por query vacía")
	}
}
