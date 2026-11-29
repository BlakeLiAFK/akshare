package fund

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceETFStatusAndEmpty(t *testing.T) {
	for _, status := range []int{200, 429, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			testhttp.Stub(t, func(*http.Request) (int, string, error) { return status, `{"data":{"klines":[]}}`, nil })
			rows, err := FundEtfHistEm("510300", "daily", "20261123", "20261127", "")
			if status == 200 {
				require.NoError(t, err)
				require.NotNil(t, rows)
				require.Empty(t, rows)
				return
			}
			var upstream *utils.HTTPStatusError
			require.ErrorAs(t, err, &upstream)
			require.Equal(t, status, upstream.StatusCode)
			require.Nil(t, rows)
		})
	}
	testhttp.Stub(t, func(*http.Request) (int, string, error) { return 200, `{"message":"refused"}`, nil })
	_, err := FundEtfHistEm("510300", "daily", "20261123", "20261127", "")
	require.Error(t, err)
}
