<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# spot

[API 索引](README.md) · [Go 源码](../spot) · [维护说明](maintenance.md)

## 目录

- [`SpotGoldenBenchmarkSge`](#spotgoldenbenchmarksge)
- [`SpotHistSge`](#spothistsge)
- [`SpotPriceQh`](#spotpriceqh)
- [`SpotPriceTableQh`](#spotpricetableqh)
- [`SpotQuotationsSge`](#spotquotationssge)
- [`SpotSilverBenchmarkSge`](#spotsilverbenchmarksge)
- [`SpotSymbolTableSge`](#spotsymboltablesge)

<a id="spotgoldenbenchmarksge"></a>

## SpotGoldenBenchmarkSge

```go
func SpotGoldenBenchmarkSge() ([]SgeBenchmarkItem, error)
```

SpotGoldenBenchmarkSge 获取上海黄金交易所-数据资讯-上海金基准价-历史数据

目标地址: [https://www.sge.com.cn/sjzx/jzj](https://www.sge.com.cn/sjzx/jzj)

返回:

  - \[]SgeBenchmarkItem: 上海金基准价数据列表
  - error: 错误信息

[源码](../spot/spot_sge.go)

<a id="spothistsge"></a>

## SpotHistSge

```go
func SpotHistSge(symbol string) ([]SgeHistItem, error)
```

SpotHistSge 获取上海黄金交易所-数据资讯-行情走势-历史数据

目标地址: [https://www.sge.com.cn/sjzx/mrhq](https://www.sge.com.cn/sjzx/mrhq)

参数:

  - symbol: 品种代码，如 "Au99.99"，可通过 SpotSymbolTableSge() 获取品种表

返回:

  - \[]SgeHistItem: 历史数据列表
  - error: 错误信息

[源码](../spot/spot_sge.go)

<a id="spotpriceqh"></a>

## SpotPriceQh

```go
func SpotPriceQh(symbol string) ([]SpotPriceItem, error)
```

SpotPriceQh 获取99期货-数据-期现-现货走势

目标地址: [https://www.99qh.com/data/spotTrend](https://www.99qh.com/data/spotTrend)

参数:

  - symbol: 品种名称，如 "螺纹钢"，可通过 SpotPriceTableQh() 获取品种表

返回:

  - \[]SpotPriceItem: 现货价格数据列表
  - error: 错误信息

[源码](../spot/spot_qh.go)

<a id="spotpricetableqh"></a>

## SpotPriceTableQh

```go
func SpotPriceTableQh() ([]SpotSymbolItem, error)
```

SpotPriceTableQh 获取99期货现货品种表

目标地址: [https://www.99qh.com/data/spotTrend](https://www.99qh.com/data/spotTrend)

返回:

  - \[]SpotSymbolItem: 品种列表
  - error: 错误信息

[源码](../spot/spot_qh.go)

<a id="spotquotationssge"></a>

## SpotQuotationsSge

```go
func SpotQuotationsSge(symbol string) ([]SgeQuotationItem, error)
```

SpotQuotationsSge 获取上海黄金交易所-数据资讯-行情走势-实时数据

目标地址: [https://www.sge.com.cn/](https://www.sge.com.cn/)

参数:

  - symbol: 品种代码，如 "Au99.99"，可通过 SpotSymbolTableSge() 获取品种表

返回:

  - \[]SgeQuotationItem: 实时行情数据列表
  - error: 错误信息

[源码](../spot/spot_sge.go)

<a id="spotsilverbenchmarksge"></a>

## SpotSilverBenchmarkSge

```go
func SpotSilverBenchmarkSge() ([]SgeBenchmarkItem, error)
```

SpotSilverBenchmarkSge 获取上海黄金交易所-数据资讯-上海银基准价-历史数据

目标地址: [https://www.sge.com.cn/sjzx/shyjzj](https://www.sge.com.cn/sjzx/shyjzj)

返回:

  - \[]SgeBenchmarkItem: 上海银基准价数据列表
  - error: 错误信息

[源码](../spot/spot_sge.go)

<a id="spotsymboltablesge"></a>

## SpotSymbolTableSge

```go
func SpotSymbolTableSge() ([]SgeSymbolItem, error)
```

SpotSymbolTableSge 获取上海黄金交易所品种表

目标地址: [https://www.sge.com.cn/sjzx/mrhq](https://www.sge.com.cn/sjzx/mrhq)

返回:

  - \[]SgeSymbolItem: 品种列表
  - error: 错误信息

[源码](../spot/spot_sge.go)
