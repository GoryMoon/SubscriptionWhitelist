package mojang_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"go.laravel.com/httpclient"

	"app/integrations/mojang"
)

func newTestClient(apiURL, sessionURL string) *mojang.Client {
	return mojang.NewClient(mojang.Config{
		APIBaseURL:     apiURL,
		SessionBaseURL: sessionURL,
		HTTP:           httpclient.New(httpclient.Options{}),
	})
}

func TestProfileByUsername(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/users/profiles/minecraft/Notch":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"069A79F4-44E9-4726-A5BE-FCA90E38AAF5","name":"Notch"}`))
		case "/users/profiles/minecraft/Empty":
			w.WriteHeader(http.StatusNoContent)
		case "/users/profiles/minecraft/Missing":
			w.WriteHeader(http.StatusNotFound)
		case "/users/profiles/minecraft/Limited":
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, srv.URL)

	p, err := client.ProfileByUsername(t.Context(), " Notch ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID != "069a79f4-44e9-4726-a5be-fca90e38aaf5" || p.Name != "Notch" {
		t.Fatalf("got %+v, want hyphenated lowercase uuid and Notch", p)
	}

	for _, name := range []string{"", "Empty", "Missing"} {
		if _, err := client.ProfileByUsername(t.Context(), name); !errors.Is(err, mojang.ErrNotFound) {
			t.Errorf("name=%q: got err=%v, want ErrNotFound", name, err)
		}
	}

	if _, err := client.ProfileByUsername(t.Context(), "Limited"); !errors.Is(err, mojang.ErrRateLimited) {
		t.Errorf("got err=%v, want ErrRateLimited", err)
	}
}

func TestProfilesByUsernamesChunksAndDeduplicates(t *testing.T) {
	var calls [][]string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/profiles/minecraft" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var names []string
		if err := json.NewDecoder(r.Body).Decode(&names); err != nil {
			t.Errorf("decode body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		calls = append(calls, names)

		out := make([]mojang.Profile, 0, len(names))
		for i, n := range names {
			out = append(out, mojang.Profile{
				ID:   fmt.Sprintf("AABBCCDD-0000-0000-0000-%012d", len(calls)*100+i),
				Name: n,
			})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, srv.URL)

	empty, err := client.ProfilesByUsernames(t.Context(), []string{"", "  "})
	if err != nil {
		t.Fatalf("empty input error: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("got %#v, want empty non-nil slice", empty)
	}
	if len(calls) != 0 {
		t.Fatalf("expected 0 HTTP calls for empty input, got %d", len(calls))
	}

	input := make([]string, 0, 28)
	for i := range 25 {
		input = append(input, fmt.Sprintf("Player%02d", i))
	}
	input = append(input, "player00", "PLAYER12", "  ")

	got, err := client.ProfilesByUsernames(t.Context(), input)
	if err != nil {
		t.Fatalf("batch error: %v", err)
	}
	if len(got) != 25 {
		t.Fatalf("got %d profiles, want 25", len(got))
	}
	sizes := make([]int, len(calls))
	for i, c := range calls {
		sizes[i] = len(c)
	}
	if !slices.Equal(sizes, []int{10, 10, 5}) {
		t.Fatalf("chunk sizes = %v, want [10 10 5]", sizes)
	}
	if len(got[0].ID) != 36 || strings.Count(got[0].ID, "-") != 4 || got[0].ID != strings.ToLower(got[0].ID) {
		t.Errorf("expected hyphenated lowercase UUID, got %q", got[0].ID)
	}
}

func TestProfilesByUsernamesRateLimitedReturnsPartialResults(t *testing.T) {
	var count atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if count.Add(1) == 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		var names []string
		_ = json.NewDecoder(r.Body).Decode(&names)
		out := make([]mojang.Profile, len(names))
		for i, n := range names {
			out[i] = mojang.Profile{ID: fmt.Sprintf("%032x", i), Name: n}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, srv.URL)
	input := make([]string, 15)
	for i := range input {
		input[i] = fmt.Sprintf("User%02d", i)
	}

	got, err := client.ProfilesByUsernames(t.Context(), input)
	if !errors.Is(err, mojang.ErrRateLimited) {
		t.Fatalf("got err=%v, want ErrRateLimited", err)
	}
	if len(got) != 10 {
		t.Fatalf("got %d partial profiles, want 10", len(got))
	}
}

func TestProfileByUUIDUsesSessionServer(t *testing.T) {
	undashed := "069a79f444e94726a5befca90e38aaf5"
	hyphenated := "069a79f4-44e9-4726-a5be-fca90e38aaf5"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/session/minecraft/profile/" + undashed:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"069A79F444E94726A5BEFCA90E38AAF5","name":"NewNotch"}`))
		case "/session/minecraft/profile/00000000000000000000000000000000":
			w.WriteHeader(http.StatusNoContent)
		case "/session/minecraft/profile/11111111111111111111111111111111":
			w.WriteHeader(http.StatusNotFound)
		case "/session/minecraft/profile/22222222222222222222222222222222":
			w.WriteHeader(http.StatusTooManyRequests)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := newTestClient(srv.URL, srv.URL)

	p, err := client.ProfileByUUID(t.Context(), "069A79F4-44E9-4726-A5BE-FCA90E38AAF5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID != hyphenated || p.Name != "NewNotch" {
		t.Fatalf("got %+v, want id=%s name=NewNotch", p, hyphenated)
	}

	if _, err := client.ProfileByUUID(t.Context(), "00000000000000000000000000000000"); !errors.Is(err, mojang.ErrNotFound) {
		t.Errorf("204: got %v, want ErrNotFound", err)
	}
	if _, err := client.ProfileByUUID(t.Context(), "11111111111111111111111111111111"); !errors.Is(err, mojang.ErrNotFound) {
		t.Errorf("404: got %v, want ErrNotFound", err)
	}
	if _, err := client.ProfileByUUID(t.Context(), "22222222222222222222222222222222"); !errors.Is(err, mojang.ErrRateLimited) {
		t.Errorf("429: got %v, want ErrRateLimited", err)
	}
}
