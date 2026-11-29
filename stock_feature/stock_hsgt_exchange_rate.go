package stock_feature

import "fmt"

import (
	"encoding/json"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

// StockSgtSettlementExchangeRateSzse 深交所-港股通结算汇率
func StockSgtSettlementExchangeRateSzse() (dataframe.DataFrame, error) {
	url := "https://www.szse.cn/api/report/ShowReport/data"
	params := map[string]string{
		"SHOWTYPE":  "JSON",
		"CATALOGID": "SGT_SJHB",
		"PAGENO":    "1",
		"random":    "0.123",
	}

	resp, err := utils.GetWithSzseHeaders(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSzse: 上游请求或解析失败: %w", err)
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSzse: 上游请求或解析失败: %w", err)
	}

	if len(result) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSzse: 上游响应缺失或格式无效")
	}

	data, ok := result[0]["data"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSzse: 上游响应缺失或格式无效")
	}

	headers := []string{"适用日期", "买入结算汇率", "卖出结算汇率"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "syrq"),
				getStringFeature(m, "mrhl"),
				getStringFeature(m, "mchl"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

// StockSgtReferenceExchangeRateSzse 深交所-港股通参考汇率
func StockSgtReferenceExchangeRateSzse() (dataframe.DataFrame, error) {
	url := "https://www.szse.cn/api/report/ShowReport/data"
	params := map[string]string{
		"SHOWTYPE":  "JSON",
		"CATALOGID": "SGT_CKHB",
		"PAGENO":    "1",
		"random":    "0.123",
	}

	resp, err := utils.GetWithSzseHeaders(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSzse: 上游请求或解析失败: %w", err)
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSzse: 上游请求或解析失败: %w", err)
	}

	if len(result) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSzse: 上游响应缺失或格式无效")
	}

	data, ok := result[0]["data"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSzse: 上游响应缺失或格式无效")
	}

	headers := []string{"适用日期", "买入参考汇率", "卖出参考汇率"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "syrq"),
				getStringFeature(m, "mrhl"),
				getStringFeature(m, "mchl"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

// StockSgtReferenceExchangeRateSse 上交所-港股通参考汇率
func StockSgtReferenceExchangeRateSse() (dataframe.DataFrame, error) {
	url := "https://query.sse.com.cn/commonQuery.do"
	params := map[string]string{
		"sqlId":              "COMMON_SSE_ZQPZ_CXJJ_SGTJLB_L",
		"pageHelp.pageSize":  "50",
		"pageHelp.pageNo":    "1",
		"pageHelp.beginPage": "1",
		"pageHelp.cacheSize": "1",
	}

	resp, err := utils.GetWithSSEHeaders(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSse: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSse: 上游请求或解析失败: %w", err)
	}

	data, ok := result["result"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtReferenceExchangeRateSse: 上游响应缺失或格式无效")
	}

	headers := []string{"适用日期", "买入参考汇率", "卖出参考汇率"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "EFFECTIVEDATE"),
				getStringFeature(m, "BUYPRICE"),
				getStringFeature(m, "SELLPRICE"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

// StockSgtSettlementExchangeRateSse 上交所-港股通结算汇率
func StockSgtSettlementExchangeRateSse() (dataframe.DataFrame, error) {
	url := "https://query.sse.com.cn/commonQuery.do"
	params := map[string]string{
		"sqlId":              "COMMON_SSE_ZQPZ_CXJJ_SGTSJLB_L",
		"pageHelp.pageSize":  "50",
		"pageHelp.pageNo":    "1",
		"pageHelp.beginPage": "1",
		"pageHelp.cacheSize": "1",
	}

	resp, err := utils.GetWithSSEHeaders(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSse: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSse: 上游请求或解析失败: %w", err)
	}

	data, ok := result["result"].([]interface{})
	if !ok || len(data) == 0 {
		return dataframe.DataFrame{}, fmt.Errorf("StockSgtSettlementExchangeRateSse: 上游响应缺失或格式无效")
	}

	headers := []string{"适用日期", "买入结算汇率", "卖出结算汇率"}
	rows := [][]string{headers}

	for _, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				getStringFeature(m, "EFFECTIVEDATE"),
				getStringFeature(m, "BUYPRICE"),
				getStringFeature(m, "SELLPRICE"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

func createSgtSettlementRateSzseSampleData() dataframe.DataFrame {
	records := [][]string{
		{"适用日期", "买入结算汇率", "卖出结算汇率"},
		{"2024-01-15", "0.9125", "0.9185"},
	}
	return dataframe.LoadRecords(records)
}

func createSgtReferenceRateSzseSampleData() dataframe.DataFrame {
	records := [][]string{
		{"适用日期", "买入参考汇率", "卖出参考汇率"},
		{"2024-01-15", "0.9120", "0.9190"},
	}
	return dataframe.LoadRecords(records)
}

func createSgtReferenceRateSseSampleData() dataframe.DataFrame {
	records := [][]string{
		{"适用日期", "买入参考汇率", "卖出参考汇率"},
		{"2024-01-15", "0.9120", "0.9190"},
	}
	return dataframe.LoadRecords(records)
}

func createSgtSettlementRateSseSampleData() dataframe.DataFrame {
	records := [][]string{
		{"适用日期", "买入结算汇率", "卖出结算汇率"},
		{"2024-01-15", "0.9125", "0.9185"},
	}
	return dataframe.LoadRecords(records)
}
