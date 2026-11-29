<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# futures_derivative

[API 索引](README.md) · [Go 源码](../futures_derivative) · [维护说明](maintenance.md)

## 目录

- [`FuturesContractInfoCffex`](#futurescontractinfocffex)
- [`FuturesContractInfoCzce`](#futurescontractinfoczce)
- [`FuturesContractInfoDce`](#futurescontractinfodce)
- [`FuturesContractInfoGfex`](#futurescontractinfogfex)
- [`FuturesContractInfoIne`](#futurescontractinfoine)
- [`FuturesContractInfoShfe`](#futurescontractinfoshfe)
- [`FuturesDisplayMainSina`](#futuresdisplaymainsina)
- [`FuturesHogCore`](#futureshogcore)
- [`FuturesHogCost`](#futureshogcost)
- [`FuturesHogSupply`](#futureshogsupply)
- [`FuturesHoldPosSina`](#futuresholdpossina)
- [`FuturesMainSina`](#futuresmainsina)
- [`FuturesSpotSys`](#futuresspotsys)
- [`MatchMainContract`](#matchmaincontract)
- [`ZhSubscribeExchangeSymbol`](#zhsubscribeexchangesymbol)

<a id="futurescontractinfocffex"></a>

## FuturesContractInfoCffex

```go
func FuturesContractInfoCffex(date string) ([]map[string]interface{}, error)
```

FuturesContractInfoCffex 中国金融期货交易所-数据-交易参数 参数: date 查询日期，格式 "20240228" 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futurescontractinfoczce"></a>

## FuturesContractInfoCzce

```go
func FuturesContractInfoCzce(date string) ([]map[string]interface{}, error)
```

FuturesContractInfoCzce 郑州商品交易所-交易数据-参考数据 参数: date 查询日期，格式 "20240228" 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futurescontractinfodce"></a>

## FuturesContractInfoDce

```go
func FuturesContractInfoDce() ([]map[string]interface{}, error)
```

FuturesContractInfoDce 大连商品交易所-业务/服务-业务参数-交易参数-合约信息查询 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futurescontractinfogfex"></a>

## FuturesContractInfoGfex

```go
func FuturesContractInfoGfex() ([]map[string]interface{}, error)
```

FuturesContractInfoGfex 广州期货交易所-业务/服务-合约信息 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futurescontractinfoine"></a>

## FuturesContractInfoIne

```go
func FuturesContractInfoIne(date string) ([]map[string]interface{}, error)
```

FuturesContractInfoIne 上海国际能源交易中心-业务指南-交易参数汇总(期货) 参数: date 查询日期，格式 "20241129" 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futurescontractinfoshfe"></a>

## FuturesContractInfoShfe

```go
func FuturesContractInfoShfe(date string) ([]map[string]interface{}, error)
```

FuturesContractInfoShfe 上海期货交易所-交易所服务-业务数据-交易参数汇总查询 参数: date 查询日期，格式 "20240513" 返回: 交易参数汇总数据

[源码](../futures_derivative/futures_contract_info.go)

<a id="futuresdisplaymainsina"></a>

## FuturesDisplayMainSina

```go
func FuturesDisplayMainSina() ([]map[string]interface{}, error)
```

FuturesDisplayMainSina 新浪主力连续合约品种一览表

[源码](../futures_derivative/futures_index_sina.go)

<a id="futureshogcore"></a>

## FuturesHogCore

```go
func FuturesHogCore(symbol string) ([]map[string]interface{}, error)
```

FuturesHogCore 玄田数据-核心数据 参数: symbol 品种类型，可选 "外三元", "内三元", "土杂猪" 返回: 生猪价格数据

[源码](../futures_derivative/futures_hog.go)

<a id="futureshogcost"></a>

## FuturesHogCost

```go
func FuturesHogCost(symbol string) ([]map[string]interface{}, error)
```

FuturesHogCost 玄田数据-成本维度 参数: symbol 品种类型，可选 "玉米", "豆粕", "二元母猪价格", "仔猪价格" 返回: 生猪成本相关数据

[源码](../futures_derivative/futures_hog.go)

<a id="futureshogsupply"></a>

## FuturesHogSupply

```go
func FuturesHogSupply(symbol string) ([]map[string]interface{}, error)
```

FuturesHogSupply 玄田数据-供应维度 参数: symbol 品种类型，可选 "猪肉批发价", "储备冻猪肉", "饲料原料数据", "白条肉",

返回: 生猪供应相关数据

[源码](../futures_derivative/futures_hog.go)

<a id="futuresholdpossina"></a>

## FuturesHoldPosSina

```go
func FuturesHoldPosSina(symbolType, contract, date string) ([]map[string]interface{}, error)
```

FuturesHoldPosSina 新浪财经-期货-成交持仓 参数: symbolType 数据类型，可选 "成交量", "多单持仓", "空单持仓"

返回: 成交持仓数据

[源码](../futures_derivative/futures_cot_sina.go)

<a id="futuresmainsina"></a>

## FuturesMainSina

```go
func FuturesMainSina(symbol, startDate, endDate string) ([]map[string]interface{}, error)
```

FuturesMainSina 新浪期货主力连续日数据 参数: symbol 品种代码，如 "V0"；startDate,endDate 日期范围，如 "20240101", "20240131"

[源码](../futures_derivative/futures_index_sina.go)

<a id="futuresspotsys"></a>

## FuturesSpotSys

```go
func FuturesSpotSys(symbol, indicator string) ([]map[string]interface{}, error)
```

FuturesSpotSys 生意社-商品与期货-现期图 参数: symbol 期货品种，如 "铜"

返回: 现期图数据

[源码](../futures_derivative/futures_spot_sys.go)

<a id="matchmaincontract"></a>

## MatchMainContract

```go
func MatchMainContract(symbol string) ([]map[string]interface{}, error)
```

MatchMainContract 获取指定交易所所有可提供数据的合约 参数: symbol 交易所代码，如 "dce", "czce", "shfe", "cffex", "gfex"

[源码](../futures_derivative/futures_index_sina.go)

<a id="zhsubscribeexchangesymbol"></a>

## ZhSubscribeExchangeSymbol

```go
func ZhSubscribeExchangeSymbol(symbol string) ([]map[string]interface{}, error)
```

ZhSubscribeExchangeSymbol 订阅指定交易所品种代码 参数: symbol 交易所代码，如 "dce", "czce", "shfe", "cffex", "gfex"

[源码](../futures_derivative/futures_index_sina.go)
