<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# fx

[API 索引](README.md) · [Go 源码](../fx) · [维护说明](maintenance.md)

## 目录

- [`CurrencyPairMap`](#currencypairmap)
- [`FxCSwapCm`](#fxcswapcm)
- [`FxPairQuote`](#fxpairquote)
- [`FxQuoteBaidu`](#fxquotebaidu)
- [`FxSpotQuote`](#fxspotquote)
- [`FxSwapQuote`](#fxswapquote)

<a id="currencypairmap"></a>

## CurrencyPairMap

```go
func CurrencyPairMap(symbol string) ([]CurrencyPairItem, error)
```

CurrencyPairMap 获取指定货币的所有可获取货币对的数据

目标地址: [https://cn.investing.com/currencies/cny-jmd](https://cn.investing.com/currencies/cny-jmd)

参数:

  - symbol: 指定货币，如 "美元", "人民币" 等

返回:

  - \[]CurrencyPairItem: 货币对数据列表
  - error: 错误信息

[源码](../fx/currency_investing.go)

<a id="fxcswapcm"></a>

## FxCSwapCm

```go
func FxCSwapCm() ([]FxCSwapItem, error)
```

FxCSwapCm 获取外汇掉期C-Swap定盘曲线

目标地址: [https://www.chinamoney.org.cn/chinese/bkcurvfsw](https://www.chinamoney.org.cn/chinese/bkcurvfsw)

返回:

  - \[]FxCSwapItem: 外汇掉期C-Swap定盘曲线数据列表
  - error: 错误信息

[源码](../fx/fx_c_swap_cm.go)

<a id="fxpairquote"></a>

## FxPairQuote

```go
func FxPairQuote() ([]FxPairQuoteItem, error)
```

FxPairQuote 获取外币对即期报价

目标地址: [http://www.chinamoney.com.cn/chinese/mkdatapfx/](http://www.chinamoney.com.cn/chinese/mkdatapfx/)

返回:

  - \[]FxPairQuoteItem: 外币对即期报价数据列表
  - error: 错误信息

[源码](../fx/fx_quote.go)

<a id="fxquotebaidu"></a>

## FxQuoteBaidu

```go
func FxQuoteBaidu(symbol string) ([]FxQuoteBaiduItem, error)
```

FxQuoteBaidu 获取百度股市通-外汇-行情榜单

目标地址: [https://gushitong.baidu.com/top/foreign-rmb](https://gushitong.baidu.com/top/foreign-rmb)

参数:

  - symbol: 货币类型，可选 "人民币" 或 "美元"

返回:

  - \[]FxQuoteBaiduItem: 外汇行情数据列表
  - error: 错误信息

[源码](../fx/fx_quote_baidu.go)

<a id="fxspotquote"></a>

## FxSpotQuote

```go
func FxSpotQuote() ([]FxSpotQuoteItem, error)
```

FxSpotQuote 获取人民币外汇即期报价

目标地址: [http://www.chinamoney.com.cn/chinese/mkdatapfx/](http://www.chinamoney.com.cn/chinese/mkdatapfx/)

返回:

  - \[]FxSpotQuoteItem: 人民币外汇即期报价数据列表
  - error: 错误信息

[源码](../fx/fx_quote.go)

<a id="fxswapquote"></a>

## FxSwapQuote

```go
func FxSwapQuote() ([]FxSwapQuoteItem, error)
```

FxSwapQuote 获取人民币外汇远掉报价

目标地址: [https://www.chinamoney.com.cn/chinese/index.html](https://www.chinamoney.com.cn/chinese/index.html)

返回:

  - \[]FxSwapQuoteItem: 人民币外汇远掉报价数据列表
  - error: 错误信息

[源码](../fx/fx_quote.go)
