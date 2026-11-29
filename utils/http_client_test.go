package utils

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/tidwall/gjson"
)

func preserveHTTPSettings(t *testing.T) {
	t.Helper()
	settings.Lock()
	base, timeout := settings.base, settings.timeout
	settings.Unlock()
	t.Cleanup(func() {
		settings.Lock()
		defer settings.Unlock()
		settings.base, settings.timeout = base, timeout
		publishHTTPSettings()
	})
}

func TestMaintenanceInFlightHTTPKeepsProxy(t *testing.T) {
	preserveHTTPSettings(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var finish sync.Once
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		fmt.Fprint(w, "old")
	}))
	defer old.Close()
	defer finish.Do(func() { close(release) })
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "new") }))
	defer next.Close()
	SetProxy(old.URL)
	SetTimeout(5 * time.Second)
	type result struct {
		body string
		err  error
	}
	done := make(chan result, 1)
	go func() { resp, err := GetText("http://unused.invalid/test", nil); done <- result{resp, err} }()
	select {
	case <-entered:
	case v := <-done:
		t.Fatalf("initial request failed: %+v", v)
	case <-time.After(5 * time.Second):
		t.Fatal("initial request did not reach old proxy")
	}
	SetGlobalProxy(next.URL)
	SetTimeout(time.Second)
	body, err := GetText("http://unused.invalid/test", nil)
	if err != nil || body != "new" {
		t.Fatalf("new snapshot = %q, %v", body, err)
	}
	finish.Do(func() { close(release) })
	v := <-done
	if v.err != nil || v.body != "old" {
		t.Fatalf("in-flight snapshot = %+v", v)
	}
}

func TestMaintenanceConcurrentHTTPAndPagination(t *testing.T) {
	preserveHTTPSettings(t)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"total":1,"diff":[{"f12":"000001"}]}}`)
	}))
	defer upstream.Close()
	SetTimeout(3 * time.Second)
	SetGlobalProxy(upstream.URL)
	var wg sync.WaitGroup
	for worker := 0; worker < 6; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 16; i++ {
				switch worker {
				case 0:
					SetTimeout(time.Duration(i+2) * time.Second)
				case 1:
					SetGlobalProxy(upstream.URL)
					scope := WithProxy(upstream.URL)
					scope.Restore()
				case 2:
					rows, err := FetchPaginatedData(upstream.URL, nil, 1)
					if err != nil || len(rows) != 1 {
						t.Errorf("pagination: %v, %v", rows, err)
					}
				case 3:
					err := FetchPaginatedDataWithCallback(upstream.URL, nil, 2, func(rows []gjson.Result, page int) error {
						if page != 1 || len(rows) != 1 {
							return fmt.Errorf("unexpected page %d: %v", page, rows)
						}
						return nil
					})
					if err != nil {
						t.Error(err)
					}
				default:
					if _, err := Get(upstream.URL, nil); err != nil {
						t.Error(err)
					}
				}
			}
		}()
	}
	wg.Wait()
	if got := defaultHTTP.Load().timeout; got != 17*time.Second {
		t.Fatalf("pagination overwrote default timeout: %s", got)
	}
}

func TestMaintenanceProxyScopesAndIndependentClients(t *testing.T) {
	preserveHTTPSettings(t)
	p1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "one") }))
	defer p1.Close()
	p2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "two") }))
	defer p2.Close()
	a, err := NewHTTPClient(HTTPClientOptions{Proxy: p1.URL, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewHTTPClient(HTTPClientOptions{Proxy: p2.URL, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	SetGlobalProxy("")
	outer := WithProxy(p1.URL)
	defer outer.Restore()
	inner := WithProxy(p2.URL)
	defer inner.Restore()
	outer.Restore()
	if GetGlobalProxy() != p2.URL {
		t.Fatal("removing outer scope disturbed inner")
	}
	SetGlobalProxy(p1.URL)
	if GetGlobalProxy() != p2.URL {
		t.Fatal("base setting disturbed inner")
	}
	inner.Restore()
	if GetGlobalProxy() != p1.URL {
		t.Fatal("base setting not restored")
	}
	for _, tc := range []struct {
		client *resty.Client
		want   string
	}{{a, "one"}, {b, "two"}} {
		resp, err := tc.client.R().Get("http://unused.invalid/test")
		if err != nil || resp.String() != tc.want {
			t.Fatalf("isolated client: %v, %v", resp, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := GetWithContext(ctx, p1.URL, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel error=%v", err)
	}
}

func TestMaintenanceHTTPSnapshotRetainsCookies(t *testing.T) {
	preserveHTTPSettings(t)
	SetGlobalProxy("")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/set" {
			http.SetCookie(w, &http.Cookie{Name: "fixture", Value: "yes", Path: "/"})
			return
		}
		if c, e := r.Cookie("fixture"); e == nil {
			fmt.Fprint(w, c.Value)
		}
	}))
	defer upstream.Close()
	if _, err := Get(upstream.URL+"/set", nil); err != nil {
		t.Fatal(err)
	}
	SetTimeout(17 * time.Second)
	if body, err := GetText(upstream.URL+"/read", nil); err != nil || body != "yes" {
		t.Fatalf("new snapshot: %q %v", body, err)
	}
	if resp, err := scopedGetter(time.Second)(upstream.URL+"/read", nil); err != nil || resp.String() != "yes" {
		t.Fatalf("scoped snapshot: %v %v", resp, err)
	}
	isolated, err := NewHTTPClient(HTTPClientOptions{DisableProxy: true})
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := isolated.R().Get(upstream.URL + "/read"); err != nil || resp.String() != "" {
		t.Fatalf("cookies leaked to isolated client: %v %v", resp, err)
	}
}
