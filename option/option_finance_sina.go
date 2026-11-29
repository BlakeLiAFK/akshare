package option

import (
	"fmt"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// OptionFinanceSinaDetail 新浪金融期权-详细行情数据
//
// 参数:
//   - symbol: 期权品种代码，如 "510050"
//   - contract: 具体合约代码，如 "510050C2401M05000"
//
// 返回:
//   - dataframe.DataFrame: 详细行情数据
//   - error: 错误信息
//
// 数据源: https://finance.sina.com.cn/
func OptionFinanceSinaDetail(symbol, contract string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceSinaDetail: %w", utils.ErrEndpointUnavailable)
}

// OptionFinanceSinaChain 新浪金融期权-期权链数据
//
// 参数:
//   - symbol: 期权品种代码，如 "510050"
//   - date: 查询日期，格式 "20240101"，可选参数，默认为当前日期
//
// 返回:
//   - dataframe.DataFrame: 期权链数据
//   - error: 错误信息
//
// 数据源: https://finance.sina.com.cn/
func OptionFinanceSinaChain(symbol, date string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceSinaChain: %w", utils.ErrEndpointUnavailable)
}

// OptionFinanceSinaVolatility 新浪金融期权-波动率数据
//
// 参数:
//   - symbol: 期权品种代码，如 "510050"
//
// 返回:
//   - dataframe.DataFrame: 波动率数据
//   - error: 错误信息
//
// 数据源: https://finance.sina.com.cn/
func OptionFinanceSinaVolatility(symbol string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceSinaVolatility: %w", utils.ErrEndpointUnavailable)
}

// GetSinaFinanceOptionSymbols 获取新浪金融期权品种列表
//
// 返回:
//   - dataframe.DataFrame: 包含期权品种代码和名称的数据
func GetSinaFinanceOptionSymbols() (dataframe.DataFrame, error) {
	symbols := map[string]string{
		"510050": "50ETF期权",
		"510300": "300ETF期权",
		"510500": "500ETF期权",
		"588000": "科创50ETF期权",
		"588080": "科创50ETF期权(期权)",
		"159919": "沪深300ETF期权",
		"159915": "创业板ETF期权",
		"159901": "深100ETF期权",
	}

	var codes []string
	var names []string

	for code, name := range symbols {
		codes = append(codes, code)
		names = append(names, name)
	}

	df := dataframe.New(
		series.New(codes, series.String, "code"),
		series.New(names, series.String, "name"),
	)

	return df, nil
}
