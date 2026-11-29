<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# rate

[API 索引](README.md) · [Go 源码](../rate) · [维护说明](maintenance.md)

## 目录

- [`RateLpr`](#ratelpr)
- [`RateShibor`](#rateshibor)
- [`RepoRateHist`](#reporatehist)
- [`RepoRateQuery`](#reporatequery)

<a id="ratelpr"></a>

## RateLpr

```go
func RateLpr() ([]LPRRate, error)
```

RateLpr 获取LPR利率数据

目标地址: [https://www.chinamoney.com.cn/chinese/bklpr/](https://www.chinamoney.com.cn/chinese/bklpr/)

返回:

  - \[]LPRRate: LPR利率数据列表
  - error: 错误信息

[源码](../rate/interbank_rate.go)

<a id="rateshibor"></a>

## RateShibor

```go
func RateShibor() ([]ShiborRate, error)
```

RateShibor 获取Shibor利率数据

目标地址: [https://www.shibor.org/](https://www.shibor.org/)

返回:

  - \[]ShiborRate: Shibor利率数据列表
  - error: 错误信息

[源码](../rate/interbank_rate.go)

<a id="reporatehist"></a>

## RepoRateHist

```go
func RepoRateHist(startDate, endDate string) ([]RepoRateItem, error)
```

RepoRateHist 获取回购定盘利率历史数据

目标地址: [https://www.chinamoney.com.cn/chinese/bkfrr/](https://www.chinamoney.com.cn/chinese/bkfrr/)

参数:

  - startDate: 开始日期，格式 "20200930"
  - endDate: 结束日期，格式 "20201029"

返回:

  - \[]RepoRateItem: 回购定盘利率历史数据列表
  - error: 错误信息

[源码](../rate/interbank_rate.go)

<a id="reporatequery"></a>

## RepoRateQuery

```go
func RepoRateQuery(symbol string) ([]RepoRateItem, error)
```

RepoRateQuery 获取回购定盘利率查询数据

目标地址: [https://www.chinamoney.com.cn/chinese/bkfrr/](https://www.chinamoney.com.cn/chinese/bkfrr/)

参数:

  - symbol: "回购定盘利率" 或 "银银间回购定盘利率"

返回:

  - \[]RepoRateItem: 回购定盘利率数据列表
  - error: 错误信息

[源码](../rate/interbank_rate.go)
