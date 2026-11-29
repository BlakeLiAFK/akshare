package stock_feature

import "fmt"

import (
	"encoding/json"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

// StockAGxlLg 乐估乐股-股息率
func StockAGxlLg() (dataframe.DataFrame, error) {
	url := "https://legulegu.com/api/stockdata/dividend-yield"
	params := map[string]string{
		"token": "0123456789",
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockAGxlLg: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockAGxlLg: 上游请求或解析失败: %w", err)
	}

	data, ok := result["data"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockAGxlLg: 上游响应缺失或格式无效")
	}

	headers := []string{"日期", "股息率", "收盘价"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "date"),
				getStringFeature(m, "dividendYield"),
				getStringFeature(m, "close"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

func createGxlSampleData() dataframe.DataFrame {
	records := [][]string{
		{"日期", "股息率", "收盘价"},
		{"2024-01-15", "2.85", "3000.00"},
	}
	return dataframe.LoadRecords(records)
}
