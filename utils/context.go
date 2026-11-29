package utils

// Config is a view of the process-wide HTTP configuration. Its zero value is
// usable and refers to the same settings as GetConfig.
type Config struct{}

var globalConfig Config

// GetConfig returns the process-wide HTTP settings.
func GetConfig() *Config { return &globalConfig }

// SetProxy changes the default proxy for new requests.
func (*Config) SetProxy(proxy string) { SetProxy(proxy) }

// GetProxy returns the effective explicitly configured proxy, or an empty
// string when no explicit proxy URL is active.
func (*Config) GetProxy() string { return GetGlobalProxy() }

// SetGlobalProxy changes the default proxy for new requests.
func SetGlobalProxy(proxy string) { SetProxy(proxy) }

// GetGlobalProxy returns the effective explicitly configured proxy.
func GetGlobalProxy() string { return defaultHTTP.Load().proxy.value }

// ProxyScope represents a temporary process-wide proxy override.
type ProxyScope struct{ policy proxyPolicy }

// WithProxy temporarily overrides the global proxy for new requests.
// This affects all goroutines. Use NewHTTPClient for request isolation.
// An invalid proxy does not change the active configuration.
func WithProxy(proxy string) *ProxyScope {
	p, err := parseProxy(proxy)
	scope := &ProxyScope{policy: p}
	if err != nil {
		return scope
	}
	settings.Lock()
	defer settings.Unlock()
	settings.scopes = append(settings.scopes, scope)
	publishHTTPSettings()
	return scope
}

// Restore removes this override. It is safe to call repeatedly or out of order.
func (s *ProxyScope) Restore() {
	if s == nil {
		return
	}
	settings.Lock()
	defer settings.Unlock()
	for i, scope := range settings.scopes {
		if scope == s {
			copy(settings.scopes[i:], settings.scopes[i+1:])
			settings.scopes[len(settings.scopes)-1] = nil
			settings.scopes = settings.scopes[:len(settings.scopes)-1]
			publishHTTPSettings()
			return
		}
	}
}
