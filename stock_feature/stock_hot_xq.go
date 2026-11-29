package stock_feature

import "fmt"

import (
	"encoding/json"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

// StockHotFollowXq 雪球-关注人数
// symbol: 类型 "沪深", "港股", "美股"
func StockHotFollowXq(symbol string) (dataframe.DataFrame, error) {
	marketMap := map[string]string{
		"沪深": "CN",
		"港股": "HK",
		"美股": "US",
	}

	market, ok := marketMap[symbol]
	if !ok {
		market = "CN"
	}

	url := "https://stock.xueqiu.com/v5/stock/hot_stock/list.json"
	params := map[string]string{
		"size":   "100",
		"_type":  "10",
		"type":   "10",
		"market": market,
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotFollowXq: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotFollowXq: 上游请求或解析失败: %w", err)
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotFollowXq: 上游响应缺失或格式无效")
	}

	items, ok := data["items"].([]interface{})
	if !ok || len(items) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotFollowXq: 上游响应缺失或格式无效")
	}

	headers := []string{"排名", "代码", "名称", "关注人数", "关注增量"}
	rows := [][]string{headers}

	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "rank"),
				getStringFeature(m, "code"),
				getStringFeature(m, "name"),
				getStringFeature(m, "follow_count"),
				getStringFeature(m, "follow_increase"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

// StockHotTweetXq 雪球-讨论数
// symbol: 类型 "沪深", "港股", "美股"
func StockHotTweetXq(symbol string) (dataframe.DataFrame, error) {
	marketMap := map[string]string{
		"沪深": "CN",
		"港股": "HK",
		"美股": "US",
	}

	market, ok := marketMap[symbol]
	if !ok {
		market = "CN"
	}

	url := "https://stock.xueqiu.com/v5/stock/hot_stock/list.json"
	params := map[string]string{
		"size":   "100",
		"_type":  "11",
		"type":   "11",
		"market": market,
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotTweetXq: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotTweetXq: 上游请求或解析失败: %w", err)
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotTweetXq: 上游响应缺失或格式无效")
	}

	items, ok := data["items"].([]interface{})
	if !ok || len(items) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotTweetXq: 上游响应缺失或格式无效")
	}

	headers := []string{"排名", "代码", "名称", "讨论数", "讨论增量"}
	rows := [][]string{headers}

	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "rank"),
				getStringFeature(m, "code"),
				getStringFeature(m, "name"),
				getStringFeature(m, "tweet_count"),
				getStringFeature(m, "tweet_increase"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

// StockHotDealXq 雪球-交易热度
// symbol: 类型 "沪深", "港股", "美股"
func StockHotDealXq(symbol string) (dataframe.DataFrame, error) {
	marketMap := map[string]string{
		"沪深": "CN",
		"港股": "HK",
		"美股": "US",
	}

	market, ok := marketMap[symbol]
	if !ok {
		market = "CN"
	}

	url := "https://stock.xueqiu.com/v5/stock/hot_stock/list.json"
	params := map[string]string{
		"size":   "100",
		"_type":  "12",
		"type":   "12",
		"market": market,
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotDealXq: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotDealXq: 上游请求或解析失败: %w", err)
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotDealXq: 上游响应缺失或格式无效")
	}

	items, ok := data["items"].([]interface{})
	if !ok || len(items) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockHotDealXq: 上游响应缺失或格式无效")
	}

	headers := []string{"排名", "代码", "名称", "交易热度", "热度增量"}
	rows := [][]string{headers}

	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "rank"),
				getStringFeature(m, "code"),
				getStringFeature(m, "name"),
				getStringFeature(m, "deal_count"),
				getStringFeature(m, "deal_increase"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

func createHotFollowSampleData() dataframe.DataFrame {
	records := [][]string{
		{"排名", "代码", "名称", "关注人数", "关注增量"},
		{"1", "SH600519", "贵州茅台", "1256895", "5236"},
	}
	return dataframe.LoadRecords(records)
}

func createHotTweetSampleData() dataframe.DataFrame {
	records := [][]string{
		{"排名", "代码", "名称", "讨论数", "讨论增量"},
		{"1", "SH600519", "贵州茅台", "85623", "1256"},
	}
	return dataframe.LoadRecords(records)
}

func createHotDealSampleData() dataframe.DataFrame {
	records := [][]string{
		{"排名", "代码", "名称", "交易热度", "热度增量"},
		{"1", "SH600519", "贵州茅台", "9856", "523"},
	}
	return dataframe.LoadRecords(records)
}
