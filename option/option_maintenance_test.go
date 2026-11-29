package option

import (
	"net/http"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceUnimplementedOptionsRejectFabricatedPrices(t *testing.T) {
	testhttp.Stub(t, func(*http.Request) (int, string, error) {
		t.Fatal("placeholder must not contact provider")
		return 0, "", nil
	})
	for _, fn := range []func() (dataframe.DataFrame, error){
		func() (dataframe.DataFrame, error) { return OptionFinanceSSE("510050") },
		func() (dataframe.DataFrame, error) { return OptionFinanceSZSE("159919") },
		func() (dataframe.DataFrame, error) { return OptionFinanceDaily("510050", "20261123", "20261127") },
		func() (dataframe.DataFrame, error) { return OptionFinanceSinaDetail("510050", "contract") },
		func() (dataframe.DataFrame, error) { return OptionFinanceSinaChain("510050", "") },
		func() (dataframe.DataFrame, error) { return OptionFinanceSinaVolatility("510050") },
	} {
		rows, err := fn()
		require.ErrorIs(t, err, utils.ErrEndpointUnavailable)
		require.Zero(t, rows.Nrow())
	}
}
