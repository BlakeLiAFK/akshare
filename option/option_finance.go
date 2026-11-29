package option

import (
	"fmt"
	"strings"

	"github.com/BlakeLiAFK/akshare/utils"
	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// OptionFinance 金融期权-实时行情数据
//
// 参数:
//   - exchange: 交易所代码，如 "SSE" (上交所), "SZSE" (深交所)
//   - symbol: 期权品种代码，如 "510050"
//
// 返回:
//   - dataframe.DataFrame: 实时行情数据
//   - error: 错误信息
//
// 数据源: 各交易所官网
func OptionFinance(exchange, symbol string) (dataframe.DataFrame, error) {
	if exchange == "" {
		return dataframe.DataFrame{}, fmt.Errorf("交易所代码不能为空")
	}
	if symbol == "" {
		return dataframe.DataFrame{}, fmt.Errorf("品种代码不能为空")
	}

	switch strings.ToUpper(exchange) {
	case "SSE":
		return OptionFinanceSSE(symbol)
	case "SZSE":
		return OptionFinanceSZSE(symbol)
	default:
		return dataframe.DataFrame{}, fmt.Errorf("不支持的交易所: %s", exchange)
	}
}

// OptionFinanceSSE 上交所金融期权-实时行情
//
// 参数:
//   - symbol: 期权品种代码，如 "510050"
//
// 返回:
//   - dataframe.DataFrame: 实时行情数据
//   - error: 错误信息
//
// 数据源: 上海证券交易所
func OptionFinanceSSE(symbol string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceSSE: %w", utils.ErrEndpointUnavailable)
}

// OptionFinanceSZSE 深交所金融期权-实时行情
//
// 参数:
//   - symbol: 期权品种代码，如 "159919"
//
// 返回:
//   - dataframe.DataFrame: 实时行情数据
//   - error: 错误信息
//
// 数据源: 深圳证券交易所
func OptionFinanceSZSE(symbol string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceSZSE: %w", utils.ErrEndpointUnavailable)
}

// OptionFinanceDaily 金融期权-日频历史数据
//
// 参数:
//   - symbol: 期权品种代码，如 "510050"
//   - startDate: 开始日期，格式 "20240101"
//   - endDate: 结束日期，格式 "20240131"
//
// 返回:
//   - dataframe.DataFrame: 日频历史数据
//   - error: 错误信息
func OptionFinanceDaily(symbol, startDate, endDate string) (dataframe.DataFrame, error) {
	return dataframe.DataFrame{}, fmt.Errorf("OptionFinanceDaily: %w", utils.ErrEndpointUnavailable)
}

// GetFinanceOptionSymbols 获取金融期权品种列表
//
// 返回:
//   - dataframe.DataFrame: 包含期权品种代码和名称的数据
func GetFinanceOptionSymbols() (dataframe.DataFrame, error) {
	symbols := map[string]string{
		"510050": "50ETF期权",
		"510300": "300ETF期权",
		"510500": "500ETF期权",
		"588000": "科创50ETF期权",
		"588080": "科创50ETF期权(期权)",
		"159919": "沪深300ETF期权",
		"159915": "创业板ETF期权",
	}

	var codes []string
	var names []string
	var exchanges []string

	for code, name := range symbols {
		codes = append(codes, code)
		names = append(names, name)

		// 判断交易所
		exchange := "SSE"
		if strings.HasPrefix(code, "1599") {
			exchange = "SZSE"
		}
		exchanges = append(exchanges, exchange)
	}

	df := dataframe.New(
		series.New(codes, series.String, "code"),
		series.New(names, series.String, "name"),
		series.New(exchanges, series.String, "exchange"),
	)

	return df, nil
}
