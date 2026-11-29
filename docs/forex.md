<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# forex

[API 索引](README.md) · [Go 源码](../forex) · [维护说明](maintenance.md)

## 目录

- [`ForexHistEm`](#forexhistem)
- [`ForexSpotEm`](#forexspotem)
- [`GetMarketCode`](#getmarketcode)

<a id="forexhistem"></a>

## ForexHistEm

```go
func ForexHistEm(symbol string) ([]ForexHistItem, error)
```

ForexHistEm 东方财富网-行情中心-外汇市场-所有汇率-历史行情数据 symbol: 品种代码，如 "USDCNH"

[源码](../forex/forex_em.go)

<a id="forexspotem"></a>

## ForexSpotEm

```go
func ForexSpotEm() ([]ForexSpotItem, error)
```

ForexSpotEm 东方财富网-行情中心-外汇市场-所有汇率-实时行情数据

[源码](../forex/forex_em.go)

<a id="getmarketcode"></a>

## GetMarketCode

```go
func GetMarketCode(symbol string) int
```

GetMarketCode 根据货币对获取市场代码

[源码](../forex/cons.go)
