<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# interest_rate

[API 索引](README.md) · [Go 源码](../interest_rate) · [维护说明](maintenance.md)

## 目录

- [`RateInterbank`](#rateinterbank)

<a id="rateinterbank"></a>

## RateInterbank

```go
func RateInterbank(market, symbol, indicator string) ([]RateInterbankItem, error)
```

RateInterbank 获取东方财富-银行间拆借利率数据

目标地址: [https://data.eastmoney.com/shibor/shibor.aspx](https://data.eastmoney.com/shibor/shibor.aspx)

参数:

  - market: 市场，可选 "上海银行同业拆借市场", "中国银行同业拆借市场", "伦敦银行同业拆借市场", "欧洲银行同业拆借市场", "香港银行同业拆借市场", "新加坡银行同业拆借市场"
  - symbol: 品种，可选 "Shibor人民币", "Chibor人民币", "Libor英镑", "Libor欧元", "Libor美元", "Libor日元", "Euribor欧元", "Hibor美元", "Hibor人民币", "Hibor港币", "Sibor星元", "Sibor美元"
  - indicator: 期限，可选 "隔夜", "1周", "2周", "3周", "1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "1年"

返回:

  - \[]RateInterbankItem: 拆借利率数据列表
  - error: 错误信息

[源码](../interest_rate/interbank_rate_em.go)
