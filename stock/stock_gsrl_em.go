package stock

import (
	"encoding/json"
	"fmt"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
)

// StockGsrlGsdtEm 东方财富网-数据中心-股市日历-公司动态
// date: 交易日 YYYYMMDD
func StockGsrlGsdtEm(date string) (dataframe.DataFrame, error) {
	url := "https://datacenter-web.eastmoney.com/api/data/v1/get"

	dateFormatted := ""
	if len(date) == 8 {
		dateFormatted = fmt.Sprintf("%s-%s-%s", date[:4], date[4:6], date[6:])
	}

	params := map[string]string{
		"sortColumns": "SECURITY_CODE",
		"sortTypes":   "1",
		"pageSize":    "5000",
		"pageNumber":  "1",
		"columns":     "SECURITY_CODE,SECUCODE,SECURITY_NAME_ABBR,EVENT_TYPE,EVENT_CONTENT,TRADE_DATE",
		"source":      "WEB",
		"client":      "WEB",
		"reportName":  "RPT_ORGOP_ALL",
		"filter":      fmt.Sprintf("(TRADE_DATE='%s')", dateFormatted),
	}

	resp, err := utils.Get(url, params)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockGsrlGsdtEm: 上游请求或解析失败: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("StockGsrlGsdtEm: 上游请求或解析失败: %w", err)
	}

	resultData, ok := result["result"].(map[string]interface{})
	if !ok {
		return dataframe.DataFrame{}, fmt.Errorf("StockGsrlGsdtEm: 上游响应缺失或格式无效")
	}

	data, ok := resultData["data"].([]interface{})
	if !ok {
		return dataframe.DataFrame{}, fmt.Errorf("StockGsrlGsdtEm: 上游响应缺失或格式无效")
	}

	headers := []string{"序号", "代码", "简称", "事件类型", "具体事项", "交易日"}
	rows := [][]string{headers}

	for i, item := range data {
		if m, ok := item.(map[string]interface{}); ok {
			row := []string{
				fmt.Sprintf("%d", i+1),
				getString(m, "SECURITY_CODE"),
				getString(m, "SECURITY_NAME_ABBR"),
				getString(m, "EVENT_TYPE"),
				getString(m, "EVENT_CONTENT"),
				getString(m, "TRADE_DATE"),
			}
			rows = append(rows, row)
		}
	}

	return dataframe.LoadRecords(rows), nil
}

func createGsrlGsdtSampleData() dataframe.DataFrame {
	records := [][]string{
		{"序号", "代码", "简称", "事件类型", "具体事项", "交易日"},
		{"1", "000001", "平安银行", "股东大会", "召开2023年年度股东大会", "2024-01-15"},
	}
	return dataframe.LoadRecords(records)
}
