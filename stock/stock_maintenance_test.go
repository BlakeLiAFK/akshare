package stock

import (
	"errors"
	"net/http"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceSpotPagination(t *testing.T) {
	calls := 0
	testhttp.Stub(t, func(r *http.Request) (int, string, error) {
		calls++
		if r.URL.Query().Get("pn") == "1" {
			return 200, `{"data":{"total":2,"diff":[{"f12":"000001","f3":1}]}}`, nil
		}
		require.Equal(t, "2", r.URL.Query().Get("pn"))
		return 200, `{"data":{"total":2,"diff":[{"f12":"600000","f3":2}]}}`, nil
	})
	rows, err := StockZhASpotEm()
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, 2, calls)
	require.Equal(t, "600000", rows[0].Code)
}

func TestMaintenanceSpotSecondPageRefusal(t *testing.T) {
	testhttp.Stub(t, func(r *http.Request) (int, string, error) {
		if r.URL.Query().Get("pn") == "1" {
			return 200, `{"data":{"total":2,"diff":[{"f12":"000001"}]}}`, nil
		}
		return 429, `{"message":"limited"}`, nil
	})
	rows, err := StockZhASpotEm()
	require.ErrorContains(t, err, "HTTP 429")
	require.Nil(t, rows)
}

func TestMaintenanceBidAskNeverReturnsSampleData(t *testing.T) {
	source := errors.New("provider offline")
	testhttp.Stub(t, func(*http.Request) (int, string, error) { return 0, "", source })
	rows, err := StockBidAskEm("600519")
	require.ErrorIs(t, err, source)
	require.Zero(t, rows.Nrow())
}

func TestMaintenanceSpotChangingTotal(t *testing.T) {
	testhttp.Stub(t, func(r *http.Request) (int, string, error) {
		if r.URL.Query().Get("pn") == "1" {
			return 200, `{"data":{"total":3,"diff":[{"f12":"000001"}]}}`, nil
		}
		return 200, `{"data":{"total":2,"diff":[{"f12":"600000"}]}}`, nil
	})
	rows, err := StockZhASpotEm()
	require.ErrorContains(t, err, "数据总数从 3 变为 2")
	require.Nil(t, rows)
}
