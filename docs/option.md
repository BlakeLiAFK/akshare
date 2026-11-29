<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# option

[API 索引](README.md) · [Go 源码](../option) · [维护说明](maintenance.md)

## 目录

- [`ConvertDate`](#convertdate)
- [`GetCalendar`](#getcalendar)
- [`GetCzceOptionSymbols`](#getczceoptionsymbols)
- [`GetDceOptionSymbols`](#getdceoptionsymbols)
- [`GetFinanceOptionSymbols`](#getfinanceoptionsymbols)
- [`GetJSONPath`](#getjsonpath)
- [`GetLatestDataDate`](#getlatestdatadate)
- [`GetSinaFinanceOptionSymbols`](#getsinafinanceoptionsymbols)
- [`GetSinaOptionSymbols`](#getsinaoptionsymbols)
- [`LastTradingDay`](#lasttradingday)
- [`OptionCommInfo`](#optioncomminfo)
- [`OptionCommSymbol`](#optioncommsymbol)
- [`OptionCommoditySina`](#optioncommoditysina)
- [`OptionCommoditySinaAll`](#optioncommoditysinaall)
- [`OptionContractInfoCtp`](#optioncontractinfoctp)
- [`OptionCurrentCffexEm`](#optioncurrentcffexem)
- [`OptionCurrentDaySse`](#optioncurrentdaysse)
- [`OptionCurrentDaySzse`](#optioncurrentdayszse)
- [`OptionCurrentEm`](#optioncurrentem)
- [`OptionDailyStatsSse`](#optiondailystatssse)
- [`OptionDailyStatsSzse`](#optiondailystatsszse)
- [`OptionFinance`](#optionfinance)
- [`OptionFinanceDaily`](#optionfinancedaily)
- [`OptionFinanceSSE`](#optionfinancesse)
- [`OptionFinanceSZSE`](#optionfinanceszse)
- [`OptionFinanceSina`](#optionfinancesina)
- [`OptionFinanceSinaChain`](#optionfinancesinachain)
- [`OptionFinanceSinaDetail`](#optionfinancesinadetail)
- [`OptionFinanceSinaVolatility`](#optionfinancesinavolatility)
- [`OptionHistDce`](#optionhistdce)
- [`OptionHistShfe`](#optionhistshfe)
- [`OptionHistYearlyCzce`](#optionhistyearlyczce)
- [`OptionLhbEm`](#optionlhbem)
- [`OptionMargin`](#optionmargin)
- [`OptionMarginSymbol`](#optionmarginsymbol)
- [`OptionPremiumAnalysisEm`](#optionpremiumanalysisem)
- [`OptionRiskAnalysisEm`](#optionriskanalysisem)
- [`OptionRiskIndicatorSse`](#optionriskindicatorsse)
- [`OptionValueAnalysisEm`](#optionvalueanalysisem)

<a id="convertdate"></a>

## ConvertDate

```go
func ConvertDate(dateStr string) (time.Time, error)
```

ConvertDate 转换日期字符串为time.Time对象

参数:

  - dateStr: 日期字符串，格式如 "2016-01-01", "20160101", "2016/01/01"

返回:

  - time.Time: 解析后的日期对象
  - error: 错误信息

[源码](../option/cons.go)

<a id="getcalendar"></a>

## GetCalendar

```go
func GetCalendar() ([]string, error)
```

GetCalendar 获取交易日历

返回:

  - \[]string: 交易日历列表
  - error: 错误信息

[源码](../option/cons.go)

<a id="getczceoptionsymbols"></a>

## GetCzceOptionSymbols

```go
func GetCzceOptionSymbols() (dataframe.DataFrame, error)
```

GetCzceOptionSymbols 获取郑商所期权品种列表

返回:

  - dataframe.DataFrame: 包含品种代码和名称的数据

[源码](../option/option_czce.go)

<a id="getdceoptionsymbols"></a>

## GetDceOptionSymbols

```go
func GetDceOptionSymbols() (dataframe.DataFrame, error)
```

GetDceOptionSymbols 获取大连商品期权品种列表

返回:

  - dataframe.DataFrame: 包含品种代码和名称的数据

[源码](../option/option_commodity.go)

<a id="getfinanceoptionsymbols"></a>

## GetFinanceOptionSymbols

```go
func GetFinanceOptionSymbols() (dataframe.DataFrame, error)
```

GetFinanceOptionSymbols 获取金融期权品种列表

返回:

  - dataframe.DataFrame: 包含期权品种代码和名称的数据

[源码](../option/option_finance.go)

<a id="getjsonpath"></a>

## GetJSONPath

```go
func GetJSONPath(name, moduleFile string) string
```

GetJSONPath 获取JSON配置文件的路径

参数:

  - name: 文件名
  - moduleFile: 模块文件路径

返回:

  - string: JSON文件路径

[源码](../option/cons.go)

<a id="getlatestdatadate"></a>

## GetLatestDataDate

```go
func GetLatestDataDate(day time.Time) (string, error)
```

GetLatestDataDate 获取最新的有数据的交易日

参数:

  - day: 当前时间

返回:

  - string: 最新交易日字符串
  - error: 错误信息

[源码](../option/cons.go)

<a id="getsinafinanceoptionsymbols"></a>

## GetSinaFinanceOptionSymbols

```go
func GetSinaFinanceOptionSymbols() (dataframe.DataFrame, error)
```

GetSinaFinanceOptionSymbols 获取新浪金融期权品种列表

返回:

  - dataframe.DataFrame: 包含期权品种代码和名称的数据

[源码](../option/option_finance_sina.go)

<a id="getsinaoptionsymbols"></a>

## GetSinaOptionSymbols

```go
func GetSinaOptionSymbols() (dataframe.DataFrame, error)
```

GetSinaOptionSymbols 获取新浪期权品种列表

返回:

  - dataframe.DataFrame: 包含期权品种代码和名称的数据

[源码](../option/option_commodity_sina.go)

<a id="lasttradingday"></a>

## LastTradingDay

```go
func LastTradingDay(day interface{}) (string, error)
```

LastTradingDay 获取前一个交易日

参数:

  - day: 日期字符串或time.Time对象

返回:

  - string: 前一个交易日字符串
  - error: 错误信息

[源码](../option/cons.go)

<a id="optioncomminfo"></a>

## OptionCommInfo

```go
func OptionCommInfo(symbol string) ([]OptionCommInfoItem, error)
```

OptionCommInfo 获取商品期权手续费信息 [https://www.9qihuo.com/qiquanshouxufei](https://www.9qihuo.com/qiquanshouxufei) symbol: 品种名称，如 "工业硅期权"

[源码](../option/option_comm_qihuo.go)

<a id="optioncommsymbol"></a>

## OptionCommSymbol

```go
func OptionCommSymbol() ([]OptionCommSymbolItem, error)
```

OptionCommSymbol 获取商品期权品种列表 [https://www.9qihuo.com/qiquanshouxufei](https://www.9qihuo.com/qiquanshouxufei)

[源码](../option/option_comm_qihuo.go)

<a id="optioncommoditysina"></a>

## OptionCommoditySina

```go
func OptionCommoditySina(symbol string) (dataframe.DataFrame, error)
```

OptionCommoditySina 新浪商品期权-实时行情

参数:

  - symbol: 期权品种代码，如 "CU0" (铜期权)

返回:

  - dataframe.DataFrame: 实时行情数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/futures/quotes.shtml](https://finance.sina.com.cn/futures/quotes.shtml)

[源码](../option/option_commodity_sina.go)

<a id="optioncommoditysinaall"></a>

## OptionCommoditySinaAll

```go
func OptionCommoditySinaAll() (dataframe.DataFrame, error)
```

OptionCommoditySinaAll 新浪商品期权-所有品种实时行情

返回:

  - dataframe.DataFrame: 所有期权品种的实时行情数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/futures/quotes.shtml](https://finance.sina.com.cn/futures/quotes.shtml)

[源码](../option/option_commodity_sina.go)

<a id="optioncontractinfoctp"></a>

## OptionContractInfoCtp

```go
func OptionContractInfoCtp() (dataframe.DataFrame, error)
```

OptionContractInfoCtp openctp-合约信息接口-期权合约

返回:

  - dataframe.DataFrame: 期权合约信息
  - error: 错误信息

数据源: [http://openctp.cn/instruments.html](http://openctp.cn/instruments.html)

[源码](../option/option_contract_info_ctp.go)

<a id="optioncurrentcffexem"></a>

## OptionCurrentCffexEm

```go
func OptionCurrentCffexEm() ([]OptionCurrentEmItem, error)
```

OptionCurrentCffexEm 东方财富网-中金所期权行情

[源码](../option/option_em.go)

<a id="optioncurrentdaysse"></a>

## OptionCurrentDaySse

```go
func OptionCurrentDaySse() ([]OptionCurrentDaySseItem, error)
```

OptionCurrentDaySse 上海证券交易所-产品-股票期权-信息披露-当日合约 [http://www.sse.com.cn/assortment/options/disclo/preinfo/](http://www.sse.com.cn/assortment/options/disclo/preinfo/)

[源码](../option/option_current_sse.go)

<a id="optioncurrentdayszse"></a>

## OptionCurrentDaySzse

```go
func OptionCurrentDaySzse() (dataframe.DataFrame, error)
```

OptionCurrentDaySzse 深圳证券交易所-期权子网-行情数据-当日合约

返回:

  - dataframe.DataFrame: 深圳期权当日合约数据
  - error: 错误信息

数据源: [https://www.sse.org.cn/option/quotation/contract/daycontract/index.html](https://www.sse.org.cn/option/quotation/contract/daycontract/index.html)

[源码](../option/option_current_szse.go)

<a id="optioncurrentem"></a>

## OptionCurrentEm

```go
func OptionCurrentEm() ([]OptionCurrentEmItem, error)
```

OptionCurrentEm 东方财富网-行情中心-期权市场 [https://quote.eastmoney.com/center/qqsc.html](https://quote.eastmoney.com/center/qqsc.html)

[源码](../option/option_em.go)

<a id="optiondailystatssse"></a>

## OptionDailyStatsSse

```go
func OptionDailyStatsSse(date string) ([]OptionDailyStatsSseItem, error)
```

OptionDailyStatsSse 上海证券交易所-产品-股票期权-每日统计 [https://www.sse.com.cn/assortment/options/date/](https://www.sse.com.cn/assortment/options/date/) date: 交易日，格式 "20240626"

[源码](../option/option_daily_stats.go)

<a id="optiondailystatsszse"></a>

## OptionDailyStatsSzse

```go
func OptionDailyStatsSzse(date string) ([]OptionDailyStatsSzseItem, error)
```

OptionDailyStatsSzse 深圳证券交易所-市场数据-期权数据-日度概况 [https://investor.szse.cn/market/option/day/index.html](https://investor.szse.cn/market/option/day/index.html) date: 交易日，格式 "20240626"

[源码](../option/option_daily_stats.go)

<a id="optionfinance"></a>

## OptionFinance

```go
func OptionFinance(exchange, symbol string) (dataframe.DataFrame, error)
```

OptionFinance 金融期权-实时行情数据

参数:

  - exchange: 交易所代码，如 "SSE" (上交所), "SZSE" (深交所)
  - symbol: 期权品种代码，如 "510050"

返回:

  - dataframe.DataFrame: 实时行情数据
  - error: 错误信息

数据源: 各交易所官网

[源码](../option/option_finance.go)

<a id="optionfinancedaily"></a>

## OptionFinanceDaily

```go
func OptionFinanceDaily(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

OptionFinanceDaily 金融期权-日频历史数据

参数:

  - symbol: 期权品种代码，如 "510050"
  - startDate: 开始日期，格式 "20240101"
  - endDate: 结束日期，格式 "20240131"

返回:

  - dataframe.DataFrame: 日频历史数据
  - error: 错误信息

[源码](../option/option_finance.go)

<a id="optionfinancesse"></a>

## OptionFinanceSSE

```go
func OptionFinanceSSE(symbol string) (dataframe.DataFrame, error)
```

OptionFinanceSSE 上交所金融期权-实时行情

参数:

  - symbol: 期权品种代码，如 "510050"

返回:

  - dataframe.DataFrame: 实时行情数据
  - error: 错误信息

数据源: 上海证券交易所

[源码](../option/option_finance.go)

<a id="optionfinanceszse"></a>

## OptionFinanceSZSE

```go
func OptionFinanceSZSE(symbol string) (dataframe.DataFrame, error)
```

OptionFinanceSZSE 深交所金融期权-实时行情

参数:

  - symbol: 期权品种代码，如 "159919"

返回:

  - dataframe.DataFrame: 实时行情数据
  - error: 错误信息

数据源: 深圳证券交易所

[源码](../option/option_finance.go)

<a id="optionfinancesina"></a>

## OptionFinanceSina

```go
func OptionFinanceSina(symbol string) (dataframe.DataFrame, error)
```

OptionFinanceSina 新浪金融期权-实时行情

参数:

  - symbol: 期权品种代码，如 "510050" (50ETF期权)

返回:

  - dataframe.DataFrame: 实时行情数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/](https://finance.sina.com.cn/)

[源码](../option/option_commodity_sina.go)

<a id="optionfinancesinachain"></a>

## OptionFinanceSinaChain

```go
func OptionFinanceSinaChain(symbol, date string) (dataframe.DataFrame, error)
```

OptionFinanceSinaChain 新浪金融期权-期权链数据

参数:

  - symbol: 期权品种代码，如 "510050"
  - date: 查询日期，格式 "20240101"，可选参数，默认为当前日期

返回:

  - dataframe.DataFrame: 期权链数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/](https://finance.sina.com.cn/)

[源码](../option/option_finance_sina.go)

<a id="optionfinancesinadetail"></a>

## OptionFinanceSinaDetail

```go
func OptionFinanceSinaDetail(symbol, contract string) (dataframe.DataFrame, error)
```

OptionFinanceSinaDetail 新浪金融期权-详细行情数据

参数:

  - symbol: 期权品种代码，如 "510050"
  - contract: 具体合约代码，如 "510050C2401M05000"

返回:

  - dataframe.DataFrame: 详细行情数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/](https://finance.sina.com.cn/)

[源码](../option/option_finance_sina.go)

<a id="optionfinancesinavolatility"></a>

## OptionFinanceSinaVolatility

```go
func OptionFinanceSinaVolatility(symbol string) (dataframe.DataFrame, error)
```

OptionFinanceSinaVolatility 新浪金融期权-波动率数据

参数:

  - symbol: 期权品种代码，如 "510050"

返回:

  - dataframe.DataFrame: 波动率数据
  - error: 错误信息

数据源: [https://finance.sina.com.cn/](https://finance.sina.com.cn/)

[源码](../option/option_finance_sina.go)

<a id="optionhistdce"></a>

## OptionHistDce

```go
func OptionHistDce(symbol, tradeDate string) (dataframe.DataFrame, error)
```

OptionHistDce 大连商品交易所-期权-日频行情数据

参数:

  - symbol: 期权品种名称，如 "聚丙烯期权"
  - tradeDate: 交易日，格式 "20251016"

返回:

  - dataframe.DataFrame: 日频行情数据
  - error: 错误信息

数据源: [http://www.dce.com.cn/](http://www.dce.com.cn/)

[源码](../option/option_commodity.go)

<a id="optionhistshfe"></a>

## OptionHistShfe

```go
func OptionHistShfe(symbol, tradeDate string) (dataframe.DataFrame, error)
```

OptionHistShfe 上海期货交易所-期权-日频行情数据

参数:

  - symbol: 期权品种代码，如 "cu" (铜)
  - tradeDate: 交易日，格式 "20251016"

返回:

  - dataframe.DataFrame: 日频行情数据
  - error: 错误信息

数据源: [https://tsite.shfe.com.cn/](https://tsite.shfe.com.cn/)

[源码](../option/option_commodity.go)

<a id="optionhistyearlyczce"></a>

## OptionHistYearlyCzce

```go
func OptionHistYearlyCzce(symbol, year string) (dataframe.DataFrame, error)
```

OptionHistYearlyCzce 郑州商品交易所-交易数据-历史行情下载-期权历史行情下载

参数:

  - symbol: 期权品种代码，如 "SR", "CF", "TA" 等
  - year: 需要获取数据的年份，注意品种的上市时间

返回:

  - dataframe.DataFrame: 指定年份的日频期权数据
  - error: 错误信息

数据源: [http://www.czce.com.cn/cn/jysj/lshqxz/H770319index\_1.htm](http://www.czce.com.cn/cn/jysj/lshqxz/H770319index_1.htm)

[源码](../option/option_czce.go)

<a id="optionlhbem"></a>

## OptionLhbEm

```go
func OptionLhbEm(symbol, indicator, tradeDate string) ([]OptionLhbEmItem, error)
```

OptionLhbEm 东方财富网-数据中心-期货期权-期权龙虎榜单 [https://data.eastmoney.com/other/qqlhb.html](https://data.eastmoney.com/other/qqlhb.html) symbol: 期权代码，如 "510050", "510300", "159919" indicator: 指标，如 "期权交易情况-认沽交易量", "期权持仓情况-认沽持仓量", "期权交易情况-认购交易量", "期权持仓情况-认购持仓量" tradeDate: 交易日期，格式 "20220121"

[源码](../option/option_lhb_em.go)

<a id="optionmargin"></a>

## OptionMargin

```go
func OptionMargin(symbol string) (dataframe.DataFrame, error)
```

OptionMargin 获取商品期权保证金

参数:

  - symbol: 商品期权品种名称，如 "原油期权"

返回:

  - dataframe.DataFrame: 商品期权保证金数据
  - error: 错误信息

数据源: [https://www.iweiai.com/qihuo/yuanyou](https://www.iweiai.com/qihuo/yuanyou)

[源码](../option/option_margin.go)

<a id="optionmarginsymbol"></a>

## OptionMarginSymbol

```go
func OptionMarginSymbol() (dataframe.DataFrame, error)
```

OptionMarginSymbol 获取商品期权品种代码和名称

返回:

  - dataframe.DataFrame: 包含品种代码和URL的数据
  - error: 错误信息

数据源: [https://www.iweiai.com/qiquan/yuanyou](https://www.iweiai.com/qiquan/yuanyou)

[源码](../option/option_margin.go)

<a id="optionpremiumanalysisem"></a>

## OptionPremiumAnalysisEm

```go
func OptionPremiumAnalysisEm() ([]OptionPremiumAnalysisEmItem, error)
```

OptionPremiumAnalysisEm 东方财富网-数据中心-特色数据-期权折溢价 [https://data.eastmoney.com/other/premium.html](https://data.eastmoney.com/other/premium.html)

[源码](../option/option_analysis_em.go)

<a id="optionriskanalysisem"></a>

## OptionRiskAnalysisEm

```go
func OptionRiskAnalysisEm() ([]OptionRiskAnalysisEmItem, error)
```

OptionRiskAnalysisEm 东方财富网-数据中心-特色数据-期权风险分析 [https://data.eastmoney.com/other/riskanal.html](https://data.eastmoney.com/other/riskanal.html)

[源码](../option/option_analysis_em.go)

<a id="optionriskindicatorsse"></a>

## OptionRiskIndicatorSse

```go
func OptionRiskIndicatorSse(date string) ([]OptionRiskIndicatorSseItem, error)
```

OptionRiskIndicatorSse 上海证券交易所-产品-股票期权-期权风险指标 [http://www.sse.com.cn/assortment/options/risk/](http://www.sse.com.cn/assortment/options/risk/) date: 日期，格式 "20240626"，20150209 开始

[源码](../option/option_risk_indicator.go)

<a id="optionvalueanalysisem"></a>

## OptionValueAnalysisEm

```go
func OptionValueAnalysisEm() ([]OptionValueAnalysisEmItem, error)
```

OptionValueAnalysisEm 东方财富网-数据中心-特色数据-期权价值分析 [https://data.eastmoney.com/other/valueAnal.html](https://data.eastmoney.com/other/valueAnal.html)

[源码](../option/option_analysis_em.go)
