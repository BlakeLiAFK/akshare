package index

import (
	"net/http"
	"testing"

	"github.com/BlakeLiAFK/akshare/internal/testhttp"
	"github.com/stretchr/testify/require"
)

func TestMaintenanceDiscontinuedQVIX(t *testing.T) {
	testhttp.Stub(t, func(*http.Request) (int, string, error) {
		t.Fatal("discontinued series must not contact provider")
		return 0, "", nil
	})
	for _, fn := range []func() ([]OptionQvixMin, error){IndexOption300indexMinQvix, IndexOption1000indexMinQvix, IndexOption50indexMinQvix} {
		rows, err := fn()
		require.ErrorIs(t, err, ErrQVIXDiscontinued)
		require.Nil(t, rows)
	}
}
func TestMaintenanceETFQVIXMissingIsNotZero(t *testing.T) {
	testhttp.Stub(t, func(*http.Request) (int, string, error) {
		return 200, "time,qvix\n09:30,#NAME?\n09:31,12.6\n09:32,0\n09:33,#NUM!\n", nil
	})
	rows, err := IndexOption300etfMinQvix()
	require.NoError(t, err)
	require.Equal(t, []OptionQvixMin{{"09:31", 12.6}, {"09:32", 0}}, rows)
}
