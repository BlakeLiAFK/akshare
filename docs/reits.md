<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# reits

[API 索引](README.md) · [Go 源码](../reits) · [维护说明](maintenance.md)

## 目录

- [`ReitsHistEm`](#reitshistem)
- [`ReitsHistMinEm`](#reitshistminem)
- [`ReitsRealtimeEm`](#reitsrealtimeem)

<a id="reitshistem"></a>

## ReitsHistEm

```go
func ReitsHistEm(symbol string) ([]ReitsHistItem, error)
```

ReitsHistEm 获取东方财富网-REITs-沪深REITs-历史行情

目标地址: [https://quote.eastmoney.com/sh508097.html](https://quote.eastmoney.com/sh508097.html)

参数:

  - symbol: REITs代码，如 "508097"

返回:

  - \[]ReitsHistItem: REITs历史行情数据列表
  - error: 错误信息

[源码](../reits/reits_em.go)

<a id="reitshistminem"></a>

## ReitsHistMinEm

```go
func ReitsHistMinEm(symbol string) ([]ReitsHistMinItem, error)
```

ReitsHistMinEm 获取东方财富网-REITs-沪深REITs-分钟行情

目标地址: [https://quote.eastmoney.com/sh508097.html](https://quote.eastmoney.com/sh508097.html)

参数:

  - symbol: REITs代码，如 "508097"

返回:

  - \[]ReitsHistMinItem: REITs分钟行情数据列表
  - error: 错误信息

[源码](../reits/reits_em.go)

<a id="reitsrealtimeem"></a>

## ReitsRealtimeEm

```go
func ReitsRealtimeEm() ([]ReitsRealtimeItem, error)
```

ReitsRealtimeEm 获取东方财富网-REITs-沪深REITs-实时行情

目标地址: [http://quote.eastmoney.com/center/gridlist.html#fund\_reits\_all](http://quote.eastmoney.com/center/gridlist.html#fund_reits_all)

返回:

  - \[]ReitsRealtimeItem: REITs实时行情数据列表
  - error: 错误信息

[源码](../reits/reits_em.go)
