<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# currency

[API 索引](README.md) · [Go 源码](../currency) · [维护说明](maintenance.md)

## 目录

- [`CurrencyBocSafe`](#currencybocsafe)
- [`CurrencyBocSina`](#currencybocsina)
- [`CurrencyConvert`](#currencyconvert)
- [`CurrencyCurrencies`](#currencycurrencies)
- [`CurrencyHistory`](#currencyhistory)
- [`CurrencyLatest`](#currencylatest)
- [`CurrencyTimeSeries`](#currencytimeseries)

<a id="currencybocsafe"></a>

## CurrencyBocSafe

```go
func CurrencyBocSafe() ([]map[string]any, error)
```

CurrencyBocSafe 人民币汇率中间价

从国家外汇管理局获取人民币汇率中间价数据 该接口会合并历史Excel数据和最新POST请求数据

返回:

  - \[]map\[string]any: 汇率数据列表，每个元素包含日期和各货币汇率
  - error: 错误信息

[源码](../currency/currency_boc_safe.go)

<a id="currencybocsina"></a>

## CurrencyBocSina

```go
func CurrencyBocSina(symbol, startDate, endDate string) ([]CurrencyBocSinaItem, error)
```

CurrencyBocSina 中国银行人民币牌价历史数据查询

从新浪财经获取中国银行人民币外汇牌价历史数据

参数:

  - symbol: 货币名称，如 "美元"、"欧元"、"英镑" 等 支持的货币: 美元、英镑、欧元、澳门元、泰国铢、菲律宾比索、港币、瑞士法郎、新加坡元、 瑞典克朗、丹麦克朗、挪威克朗、日元、加拿大元、澳大利亚元、新西兰元、韩国元
  - startDate: 开始日期，格式 "20230304"
  - endDate: 结束日期，格式 "20231110"

返回:

  - \[]CurrencyBocSinaItem: 中行人民币牌价历史数据列表
  - error: 错误信息

[源码](../currency/currency_boc_sina.go)

<a id="currencyconvert"></a>

## CurrencyConvert

```go
func CurrencyConvert(from, to string, amount float64, apiKey string) (*CurrencyConvertResult, error)
```

CurrencyConvert 货币转换

从 currencyscoop.com 进行货币转换计算（需要API Key）

参数:

  - from: 源货币代码，如 "USD"
  - to: 目标货币代码，如 "CNY"
  - amount: 源货币金额
  - apiKey: CurrencyScoop API Key

返回:

  - \*CurrencyConvertResult: 转换结果
  - error: 错误信息

[源码](../currency/currency.go)

<a id="currencycurrencies"></a>

## CurrencyCurrencies

```go
func CurrencyCurrencies(cType, apiKey string) ([]CurrencyCurrenciesItem, error)
```

CurrencyCurrencies 获取货币列表

从 currencyscoop.com 获取支持的货币列表（需要API Key）

参数:

  - cType: 货币类型，目前只支持 "fiat"（法定货币）
  - apiKey: CurrencyScoop API Key

返回:

  - \[]CurrencyCurrenciesItem: 货币列表
  - error: 错误信息

[源码](../currency/currency.go)

<a id="currencyhistory"></a>

## CurrencyHistory

```go
func CurrencyHistory(base, date, symbols, apiKey string) ([]CurrencyHistoryItem, error)
```

CurrencyHistory 获取历史汇率数据

从 currencyscoop.com 获取指定日期的历史汇率数据（需要API Key）

参数:

  - base: 基准货币代码，如 "USD"
  - date: 日期，格式 "2023-02-03"
  - symbols: 目标货币代码列表，多个用逗号分隔，空字符串表示所有货币
  - apiKey: CurrencyScoop API Key

返回:

  - \[]CurrencyHistoryItem: 历史汇率数据列表
  - error: 错误信息

[源码](../currency/currency.go)

<a id="currencylatest"></a>

## CurrencyLatest

```go
func CurrencyLatest(base, symbols, apiKey string) ([]CurrencyLatestItem, error)
```

CurrencyLatest 获取最新汇率数据

从 currencyscoop.com 获取最新汇率数据（需要API Key）

参数:

  - base: 基准货币代码，如 "USD"
  - symbols: 目标货币代码列表，多个用逗号分隔，如 "CNY,EUR,GBP"，空字符串表示所有货币
  - apiKey: CurrencyScoop API Key（在 [https://currencyscoop.com/](https://currencyscoop.com/) 注册获取）

返回:

  - \[]CurrencyLatestItem: 最新汇率数据列表
  - error: 错误信息

[源码](../currency/currency.go)

<a id="currencytimeseries"></a>

## CurrencyTimeSeries

```go
func CurrencyTimeSeries(base, startDate, endDate, symbols, apiKey string) (map[string][]CurrencyHistoryItem, error)
```

CurrencyTimeSeries 获取汇率时间序列数据

从 currencyscoop.com 获取时间序列汇率数据（需要API Key和特殊权限）

参数:

  - base: 基准货币代码，如 "USD"
  - startDate: 开始日期，格式 "2023-02-03"
  - endDate: 结束日期，格式 "2023-03-04"
  - symbols: 目标货币代码列表，多个用逗号分隔，空字符串表示所有货币
  - apiKey: CurrencyScoop API Key

返回:

  - map\[string]\[]CurrencyHistoryItem: 时间序列数据，key为日期，value为该日期的汇率列表
  - error: 错误信息

[源码](../currency/currency.go)
