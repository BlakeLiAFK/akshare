package stock_feature

import "fmt"

import (
	"encoding/json"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

// StockMarketActivityLegu 乐估乐股-市场活跃度
func StockMarketActivityLegu() (dataframe.DataFrame, error) {
	url := "https://legulegu.com/api/stockdata/market-activity"
	params := map[string]string{
		"token": "0123456789",
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockMarketActivityLegu: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockMarketActivityLegu: 上游请求或解析失败: %w", err)
	}

	data, ok := result["data"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockMarketActivityLegu: 上游响应缺失或格式无效")
	}

	headers := []string{"日期", "活跃度", "收盘价"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "date"),
				getStringFeature(m, "activity"),
				getStringFeature(m, "close"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

func createMarketActivitySampleData() dataframe.DataFrame {
	records := [][]string{
		{"日期", "活跃度", "收盘价"},
		{"2024-01-15", "65.5", "3000.00"},
	}
	return dataframe.LoadRecords(records)
}
