<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# fortune

[API 索引](README.md) · [Go 源码](../fortune) · [维护说明](maintenance.md)

## 目录

- [`ForbesRank`](#forbesrank)
- [`FortuneRank`](#fortunerank)
- [`HurunRank`](#hurunrank)
- [`IndexBloombergBillionaires`](#indexbloombergbillionaires)
- [`IndexBloombergBillionairesHist`](#indexbloombergbillionaireshist)
- [`XincaifuRank`](#xincaifurank)

<a id="forbesrank"></a>

## ForbesRank

```go
func ForbesRank(symbol string) ([]ForbesRankItem, error)
```

ForbesRank 获取福布斯中国榜单

目标地址: [https://www.forbeschina.com/lists](https://www.forbeschina.com/lists)

参数:

  - symbol: 榜单名称，如 "2021福布斯中国创投人100" 等

返回:

  - \[]ForbesRankItem: 榜单数据列表
  - error: 错误信息

[源码](../fortune/fortune_forbes_500.go)

<a id="fortunerank"></a>

## FortuneRank

```go
func FortuneRank(year string) ([]Fortune500Item, error)
```

FortuneRank 获取历年世界500强榜单数据

目标地址: [https://www.fortunechina.com/fortune500/index.htm](https://www.fortunechina.com/fortune500/index.htm)

参数:

  - year: 年份，从1996年开始

返回:

  - \[]Fortune500Item: 财富500强数据列表
  - error: 错误信息

[源码](../fortune/fortune_500.go)

<a id="hurunrank"></a>

## HurunRank

```go
func HurunRank(indicator string, year string) ([]HurunRankItem, error)
```

HurunRank 获取胡润排行榜

目标地址: [https://www.hurun.net/CN/HuList/Index](https://www.hurun.net/CN/HuList/Index)

参数:

  - indicator: 榜单类型，可选 "胡润百富榜", "胡润全球富豪榜", "胡润全球独角兽榜" 等
  - year: 年份

返回:

  - \[]HurunRankItem: 榜单数据列表
  - error: 错误信息

[源码](../fortune/fortune_hurun.go)

<a id="indexbloombergbillionaires"></a>

## IndexBloombergBillionaires

```go
func IndexBloombergBillionaires() ([]BloombergBillionaireItem, error)
```

IndexBloombergBillionaires 获取彭博亿万富豪指数

目标地址: [https://www.bloomberg.com/billionaires/](https://www.bloomberg.com/billionaires/)

返回:

  - \[]BloombergBillionaireItem: 富豪数据列表
  - error: 错误信息

[源码](../fortune/fortune_bloomberg.go)

<a id="indexbloombergbillionaireshist"></a>

## IndexBloombergBillionairesHist

```go
func IndexBloombergBillionairesHist(year string) ([]BloombergBillionaireItem, error)
```

IndexBloombergBillionairesHist 获取彭博亿万富豪指数历史数据

目标地址: [https://stats.areppim.com/stats/links\_billionairexlists.htm](https://stats.areppim.com/stats/links_billionairexlists.htm)

参数:

  - year: 年份，如 "2021", "2019", "2018" 等

返回:

  - \[]BloombergBillionaireItem: 富豪数据列表
  - error: 错误信息

[源码](../fortune/fortune_bloomberg.go)

<a id="xincaifurank"></a>

## XincaifuRank

```go
func XincaifuRank(year string) ([]XincaifuRankItem, error)
```

XincaifuRank 获取新财富500人富豪榜

目标地址: [http://www.xcf.cn/zhuanti/ztzz/hdzt1/500frb/index.html](http://www.xcf.cn/zhuanti/ztzz/hdzt1/500frb/index.html)

参数:

  - year: 年份，从2003年开始

返回:

  - \[]XincaifuRankItem: 富豪榜数据列表
  - error: 错误信息

[源码](../fortune/fortune_xincaifu_500.go)
