package stock_a

import (
	"fmt"

	"github.com/BlakeLiAFK/akshare/internal/eastmoney"
	"github.com/go-gota/gota/dataframe"
)

// StockZhASpotEm 东方财富网-沪深京 A 股-实时行情
// https://quote.eastmoney.com/center/gridlist.html#hs_a_board
func StockZhASpotEm() (dataframe.DataFrame, error) {
	url := "https://82.push2.eastmoney.com/api/qt/clist/get"

	params := map[string]string{

		"po":     "1",
		"np":     "1",
		"ut":     "bd1d9ddb04089700cf9c27f6f7426281",
		"fltt":   "2",
		"invt":   "2",
		"fid":    "f12",
		"fs":     "m:0 t:6,m:0 t:80,m:1 t:2,m:1 t:23,m:0 t:81 s:2048",
		"fields": "f1,f2,f3,f4,f5,f6,f7,f8,f9,f10,f12,f13,f14,f15,f16,f17,f18,f20,f21,f23,f24,f25,f22,f11,f62,f128,f136,f115,f152",
	}
	rows, err := eastmoney.List(url, params, nil)
	if err != nil {
		return dataframe.DataFrame{}, fmt.Errorf("获取实时行情失败: %w", err)
	}
	allData := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		allData = append(allData, row.Value().(map[string]interface{}))
	}

	headers := []string{
		"序号", "代码", "名称", "最新价", "涨跌幅", "涨跌额", "成交量", "成交额",
		"振幅", "最高", "最低", "今开", "昨收", "量比", "换手率",
		"市盈率-动态", "市净率", "总市值", "流通市值", "涨速", "5分钟涨跌", "60日涨跌幅", "年初至今涨跌幅",
	}

	var records [][]string
	records = append(records, headers)

	for i, item := range allData {
		record := []string{
			fmt.Sprintf("%d", i+1),
			getString(item, "f12"),
			getString(item, "f14"),
			getString(item, "f2"),
			getString(item, "f3"),
			getString(item, "f4"),
			getString(item, "f5"),
			getString(item, "f6"),
			getString(item, "f7"),
			getString(item, "f15"),
			getString(item, "f16"),
			getString(item, "f17"),
			getString(item, "f18"),
			getString(item, "f10"),
			getString(item, "f8"),
			getString(item, "f9"),
			getString(item, "f23"),
			getString(item, "f20"),
			getString(item, "f21"),
			getString(item, "f22"),
			getString(item, "f11"),
			getString(item, "f24"),
			getString(item, "f25"),
		}
		records = append(records, record)
	}

	return dataframe.LoadRecords(records), nil
}
