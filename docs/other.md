<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# other

[API 索引](README.md) · [Go 源码](../other) · [维护说明](maintenance.md)

## 目录

- [`CarMarketCateCPCA`](#carmarketcatecpca)
- [`CarMarketCountryCPCA`](#carmarketcountrycpca)
- [`CarMarketFuelCPCA`](#carmarketfuelcpca)
- [`CarMarketManRankCPCA`](#carmarketmanrankcpca)
- [`CarMarketSegmentCPCA`](#carmarketsegmentcpca)
- [`CarMarketTotalCPCA`](#carmarkettotalcpca)
- [`CarSaleRankGasgoo`](#carsalerankgasgoo)

<a id="carmarketcatecpca"></a>

## CarMarketCateCPCA

```go
func CarMarketCateCPCA(symbol string, indicator string) ([]CarMarketCateItem, error)
```

CarMarketCateCPCA 乘联会-统计数据-车型大类

参数:

  - symbol: 车型大类，"轿车"/"MPV"/"SUV"/"占比"
  - indicator: 指标类型，"批发" 或 "零售"

返回:

  - \[]CarMarketCateItem: 车型大类数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carmarketcountrycpca"></a>

## CarMarketCountryCPCA

```go
func CarMarketCountryCPCA() ([]CarMarketCountryItem, error)
```

CarMarketCountryCPCA 乘联会-统计数据-国别细分市场

返回:

  - \[]CarMarketCountryItem: 国别细分市场数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carmarketfuelcpca"></a>

## CarMarketFuelCPCA

```go
func CarMarketFuelCPCA(symbol string) ([]CarMarketFuelItem, error)
```

CarMarketFuelCPCA 乘联会-统计数据-新能源细分市场

参数:

  - symbol: 燃料类型，"整体市场"/"销量占比-PHEV-BEV"/"销量占比-ICE-NEV"

返回:

  - \[]CarMarketFuelItem: 新能源细分市场数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carmarketmanrankcpca"></a>

## CarMarketManRankCPCA

```go
func CarMarketManRankCPCA(symbol string, indicator string) ([]CarMarketManRankItem, error)
```

CarMarketManRankCPCA 乘联会-统计数据-厂商排名

参数:

  - symbol: 统计类型，如 "狭义乘用车-单月"/"狭义乘用车-累计"/"广义乘用车-单月"/"广义乘用车-累计"
  - indicator: 指标类型，"批发" 或 "零售"

返回:

  - \[]CarMarketManRankItem: 厂商排名数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carmarketsegmentcpca"></a>

## CarMarketSegmentCPCA

```go
func CarMarketSegmentCPCA(symbol string) ([]CarMarketSegmentItem, error)
```

CarMarketSegmentCPCA 乘联会-统计数据-级别细分市场

参数:

  - symbol: 车型大类，"轿车"/"MPV"/"SUV"

返回:

  - \[]CarMarketSegmentItem: 级别细分市场数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carmarkettotalcpca"></a>

## CarMarketTotalCPCA

```go
func CarMarketTotalCPCA(symbol string, indicator string) ([]CarMarketTotalItem, error)
```

CarMarketTotalCPCA 乘联会-统计数据-总体市场

参数:

  - symbol: 车型类型，"狭义乘用车" 或 "广义乘用车"
  - indicator: 指标类型，"产量"/"批发"/"零售"/"出口"

返回:

  - \[]CarMarketTotalItem: 总体市场数据
  - error: 错误信息

[源码](../other/cpca.go)

<a id="carsalerankgasgoo"></a>

## CarSaleRankGasgoo

```go
func CarSaleRankGasgoo(symbol string, date string) ([]CarSaleRankGasgooItem, error)
```

CarSaleRankGasgoo 盖世汽车-汽车行业制造企业数据库-销量数据

参数:

  - symbol: 排行榜类型，"车企榜"/"品牌榜"/"车型榜"
  - date: 查询的年份和月份，格式 "202309"

返回:

  - \[]CarSaleRankGasgooItem: 销量排名数据
  - error: 错误信息

[源码](../other/gasgoo.go)
