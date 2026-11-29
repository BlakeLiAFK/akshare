package index

import (
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceIndexCacheIsolation(t *testing.T) {
	codeIDMap.Delete("map")
	t.Cleanup(func() { codeIDMap.Delete("map") })
	var hits atomic.Int32
	testhttp.Stub(t, func(r *http.Request) (int, string, error) {
		hits.Add(1)
		if r.URL.Query().Get("pn") == "1" {
			return 200, `{"data":{"total":2,"diff":[{"f12":"000001","f13":1}]}}`, nil
		}
		return 200, `{"data":{"total":2,"diff":[{"f12":"399001","f13":0}]}}`, nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m, err := IndexCodeIDMapEM()
			if err != nil {
				t.Error(err)
				return
			}
			if m["399001"] != "0" {
				t.Errorf("missing second-page code: %v", m)
			}
			delete(m, "000001")
		}()
	}
	wg.Wait()
	require.EqualValues(t, 2, hits.Load())
	m, err := IndexCodeIDMapEM()
	require.NoError(t, err)
	require.Equal(t, map[string]string{"000001": "1", "399001": "0"}, m)
}
