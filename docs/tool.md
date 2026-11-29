<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# tool

[API 索引](README.md) · [Go 源码](../tool) · [维护说明](maintenance.md)

## 目录

- [`ToolTradeDateHistSina`](#tooltradedatehistsina)

<a id="tooltradedatehistsina"></a>

## ToolTradeDateHistSina

```go
func ToolTradeDateHistSina() ([]TradeDate, error)
```

ToolTradeDateHistSina 新浪财经-交易日历-历史数据

数据源: [https://finance.sina.com.cn/realstock/company/klc\_td\_sh.txt](https://finance.sina.com.cn/realstock/company/klc_td_sh.txt)

返回:

  - \[]TradeDate: 交易日历列表
  - error: 错误信息

[源码](../tool/tool_trade_date_hist_sina.go)
