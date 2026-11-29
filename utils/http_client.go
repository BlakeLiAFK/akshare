package utils

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-resty/resty/v2"
)

const defaultHTTPTimeout = 30 * time.Second

type proxyPolicy struct {
	value       string
	environment bool
}

type httpSnapshot struct {
	client    *resty.Client
	transport *http.Transport
	proxy     proxyPolicy
	timeout   time.Duration
}

var defaultHTTP atomic.Pointer[httpSnapshot]

var settings = struct {
	sync.Mutex
	base    proxyPolicy
	timeout time.Duration
	scopes  []*ProxyScope
}{base: proxyPolicy{environment: true}, timeout: defaultHTTPTimeout}

var startupHTTPClient = func() *resty.Client {
	s := newHTTPSnapshot(settings.base, settings.timeout, nil)
	defaultHTTP.Store(s)
	return s.client
}()

// HTTPClient is the legacy client override. It can be assigned a fully
// configured client before starting requests. Concurrent direct mutation or
// assignment is not supported, and the package setters do not change an override.
//
// Deprecated: use NewHTTPClient for isolated clients or the package setters
// for the built-in default client. Do not mutate this pointer during use.
var HTTPClient = startupHTTPClient

// HTTPClientOptions configures a new independent client. Zero Timeout uses the
// package default; zero Proxy uses standard HTTP(S)_PROXY environment handling.
// Set DisableProxy to use a direct connection regardless of the environment.
type HTTPClientOptions struct {
	Timeout      time.Duration
	Proxy        string
	DisableProxy bool
}

// NewHTTPClient constructs an independent client with its own connection pool.
// Configure the returned Resty client before sharing it across goroutines.
func NewHTTPClient(opts HTTPClientOptions) (*resty.Client, error) {
	if opts.Timeout < 0 {
		return nil, fmt.Errorf("HTTP 超时不能为负数")
	}
	if opts.DisableProxy && opts.Proxy != "" {
		return nil, fmt.Errorf("不能同时设置代理地址和禁用代理")
	}
	p, err := parseProxy(opts.Proxy)
	if err != nil {
		return nil, err
	}
	p.environment = opts.Proxy == "" && !opts.DisableProxy
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = defaultHTTPTimeout
	}
	return newHTTPSnapshot(p, timeout, nil).client, nil
}

func parseProxy(raw string) (proxyPolicy, error) {
	if raw == "" {
		return proxyPolicy{}, nil
	}
	p, err := url.Parse(raw)
	if err != nil || p.Hostname() == "" {
		return proxyPolicy{}, fmt.Errorf("无效的 HTTP 代理地址")
	}
	switch p.Scheme {
	case "http", "https", "socks5", "socks5h":
		return proxyPolicy{value: raw}, nil
	default:
		return proxyPolicy{}, fmt.Errorf("不支持的 HTTP 代理协议")
	}
}

func newHTTPSnapshot(proxy proxyPolicy, timeout time.Duration, old *httpSnapshot) *httpSnapshot {
	var transport *http.Transport
	if old != nil && old.proxy == proxy {
		transport = old.transport
	} else {
		if base, ok := http.DefaultTransport.(*http.Transport); ok {
			transport = base.Clone()
		} else {
			transport = &http.Transport{
				DialContext:       (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
				ForceAttemptHTTP2: true, MaxIdleConns: 100, IdleConnTimeout: 90 * time.Second,
				TLSHandshakeTimeout: 10 * time.Second, ExpectContinueTimeout: time.Second,
			}
		}
		switch {
		case proxy.environment:
			transport.Proxy = http.ProxyFromEnvironment
		case proxy.value == "":
			transport.Proxy = nil
		default:
			parsed, _ := url.Parse(proxy.value) // validated before publication
			transport.Proxy = http.ProxyURL(parsed)
		}
	}
	var jar http.CookieJar
	if old != nil {
		jar = old.client.GetClient().Jar
	}
	return &httpSnapshot{client: restyFor(transport, timeout, jar), transport: transport, proxy: proxy, timeout: timeout}
}

func restyFor(transport *http.Transport, timeout time.Duration, jar http.CookieJar) *resty.Client {
	client := resty.New()
	// Preserve the library's prior cookie behavior across configuration snapshots.
	// Cookie jars created by Resty support concurrent use.
	if jar != nil {
		client.GetClient().Jar = jar
	}
	return client.SetTransport(transport).SetTimeout(timeout).
		SetRetryCount(3).
		SetRetryWaitTime(time.Second).
		SetRetryMaxWaitTime(10*time.Second).
		SetHeader("User-Agent", DefaultUserAgent).
		SetHeader("Accept", "application/json, text/plain, */*").
		SetHeader("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8").
		AddRetryCondition(func(r *resty.Response, err error) bool {
			if err != nil {
				return !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
			}
			return r != nil && (r.StatusCode() == http.StatusTooManyRequests || r.StatusCode() >= 500)
		})
}

func legacyOverride() *resty.Client {
	if HTTPClient != nil && HTTPClient != startupHTTPClient {
		return HTTPClient
	}
	return nil
}

func loadHTTPClient() *resty.Client {
	if c := legacyOverride(); c != nil {
		return c
	}
	return defaultHTTP.Load().client
}

// publishHTTPSettings is called with settings locked. Existing clients are
// never mutated. Requests that already picked a snapshot keep that snapshot.
func publishHTTPSettings() {
	p := settings.base
	if n := len(settings.scopes); n != 0 {
		p = settings.scopes[n-1].policy
	}
	old := defaultHTTP.Load()
	if old.proxy == p && old.timeout == settings.timeout {
		return
	}
	next := newHTTPSnapshot(p, settings.timeout, old)
	defaultHTTP.Store(next)
	if next.transport != old.transport {
		old.transport.CloseIdleConnections()
	}
}

// SetProxy sets the built-in proxy for new requests. Empty disables proxying;
// invalid URLs leave the prior configuration unchanged. Active WithProxy
// scopes remain in effect until restored.
func SetProxy(raw string) {
	proxy, err := parseProxy(raw)
	if err != nil {
		return
	}
	settings.Lock()
	defer settings.Unlock()
	settings.base = proxy
	publishHTTPSettings()
}

// SetTimeout sets the built-in HTTP timeout for new requests.
func SetTimeout(timeout time.Duration) {
	settings.Lock()
	defer settings.Unlock()
	settings.timeout = timeout
	publishHTTPSettings()
}

// scopedGetter snapshots proxy and transport for an entire pagination
// operation without mutating the built-in client or the legacy override.
func scopedGetter(timeout time.Duration) func(string, map[string]string) (*resty.Response, error) {
	if c := legacyOverride(); c != nil {
		return func(endpoint string, params map[string]string) (*resty.Response, error) {
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			return checkHTTPResponse(c.R().SetContext(ctx).SetQueryParams(params).Get(endpoint))
		}
	}
	s := defaultHTTP.Load()
	c := restyFor(s.transport, timeout, s.client.GetClient().Jar)
	return func(endpoint string, params map[string]string) (*resty.Response, error) {
		return checkHTTPResponse(c.R().SetQueryParams(params).Get(endpoint))
	}
}
