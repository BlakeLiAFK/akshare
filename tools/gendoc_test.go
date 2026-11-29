package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaintenanceDocsCurrent(t *testing.T) {
	if err := generate("..", true, "", true); err != nil {
		t.Fatal(err)
	}
}

func TestMaintenanceDocsSignatureAndExamples(t *testing.T) {
	for _, check := range []struct {
		file     string
		contains []string
	}{
		{"pro.md", []string{"func (d *DataApi) Query(apiName string, kwargs ...string) (map[string]interface{}, error)", "func NewDataApi(token string, timeout int) *DataApi", "func SetToken(token string) error", "client.VarietyAll()"}},
		{"tool.md", []string{"func ToolTradeDateHistSina() ([]TradeDate, error)"}},
		{"stock_feature.md", []string{"func StockZhAHistTx(symbol, startDate, endDate, adjust string) (dataframe.DataFrame, error)"}},
		{"index.md", []string{"## IndexOption300indexMinQvix", "Deprecated: 数据源已停止计算此分时序列", "## IndexOption300etfMinQvix"}},
	} {
		doc, err := os.ReadFile(filepath.Join("..", "docs", check.file))
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range check.contains {
			if !strings.Contains(string(doc), want) {
				t.Errorf("%s missing %q", check.file, want)
			}
		}
		for _, wrong := range []string{"data, err := pro.Query(", "data, err := pro.NewDataApi(", "每个map包含以下字段"} {
			if strings.Contains(string(doc), wrong) {
				t.Errorf("%s still contains an old template: %q", check.file, wrong)
			}
		}
	}
}

func TestMaintenanceDocsNoWritesOnSourceFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "air"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "air", "bad.go"), []byte("package air\nfunc Bad("), 0644); err != nil {
		t.Fatal(err)
	}
	if err := generate(dir, true, "", false); err == nil {
		t.Fatal("generation accepted invalid source")
	}
	files, err := os.ReadDir(filepath.Join(dir, "docs"))
	if err != nil || len(files) != 0 {
		t.Fatalf("files=%v err=%v", files, err)
	}
}
