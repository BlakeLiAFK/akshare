package stock_feature

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceTencentDateRangesAndVolume(t *testing.T) {
	for _, tc := range []struct{ symbol, normalized, adjust, volume string }{
		{"000001", "sz000001", "", "12300"},
		{"920599", "bj920599", "hfq", "12300"},
		{"sh689009", "sh689009", "qfq", "123"},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			calls := 0
			testhttp.Stub(t, func(r *http.Request) (int, string, error) {
				calls++
				require.Equal(t, "proxy.finance.qq.com", r.URL.Host)
				parts := strings.Split(r.URL.Query().Get("param"), ",")
				require.Equal(t, tc.normalized, parts[0])
				require.Equal(t, tc.adjust, parts[5])
				date := "2022-01-10"
				if calls == 2 {
					date = "2024-01-10"
				}
				body := fmt.Sprintf(`kline_day=%s;`, fmt.Sprintf(`{"code":0,"data":{"%s":{"%sday":[["%s","11","12","13","10","123"],["2021-12-30","11","12","13","10","123"]]}}}`, tc.normalized, tc.adjust, date))
				return 200, body, nil
			})
			rows, err := StockZhAHistTx(tc.symbol, "20220101", "2024-02-20", tc.adjust)
			require.NoError(t, err)
			require.Equal(t, 2, calls)
			require.Equal(t, 2, rows.Nrow())
			require.Equal(t, "2022-01-10", rows.Records()[1][0])
			require.Equal(t, tc.volume, rows.Records()[1][5])
			require.Equal(t, "2024-01-10", rows.Records()[2][0])
		})
	}
}

func TestMaintenanceTencentUnexpectedPayload(t *testing.T) {
	for _, body := range []string{`<html>upstream</html>`, `{"code":1}`, `{"code":0,"data":{"sz000001":{"day":[["2026-11-23","bad","12","13","10","123"]]}}}`} {
		t.Run(body, func(t *testing.T) {
			testhttp.Stub(t, func(*http.Request) (int, string, error) { return 200, body, nil })
			rows, err := StockZhAHistTx("sz000001", "20261123", "20261127", "")
			require.Error(t, err)
			require.Zero(t, rows.Nrow())
		})
	}
}
