<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# cal

[API 索引](README.md) · [Go 源码](../cal) · [维护说明](maintenance.md)

## 目录

- [`RVFromFuturesZhMinuteSina`](#rvfromfutureszhminutesina)
- [`RVFromStockZhAHistMinEM`](#rvfromstockzhahistminem)
- [`VolatilityYZRV`](#volatilityyzrv)

<a id="rvfromfutureszhminutesina"></a>

## RVFromFuturesZhMinuteSina

```go
func RVFromFuturesZhMinuteSina(symbol, period string) (dataframe.DataFrame, error)
```

RVFromFuturesZhMinuteSina 从新浪财经获取期货的分钟级历史行情数据并格式化

参数:

返回:

  - dataframe.DataFrame: 包含Date(索引),Open,High,Low,Close列的数据
  - error: 错误信息

数据源: [https://vip.stock.finance.sina.com.cn](https://vip.stock.finance.sina.com.cn)

依赖说明:

[源码](../cal/rv.go)

<a id="rvfromstockzhahistminem"></a>

## RVFromStockZhAHistMinEM

```go
func RVFromStockZhAHistMinEM(symbol, startDate, endDate, period, adjust string) (dataframe.DataFrame, error)
```

RVFromStockZhAHistMinEM 从东方财富网获取股票的分钟级历史行情数据并格式化

参数:

返回:

  - dataframe.DataFrame: 包含Date(索引),Open,High,Low,Close列的数据
  - error: 错误信息

数据源: [https://quote.eastmoney.com](https://quote.eastmoney.com)

依赖说明:

[源码](../cal/rv.go)

<a id="volatilityyzrv"></a>

## VolatilityYZRV

```go
func VolatilityYZRV(data dataframe.DataFrame) (dataframe.DataFrame, error)
```

VolatilityYZRV 计算 Yang-Zhang 已实现波动率

参数:

返回:

  - dataframe.DataFrame: 包含 date, rv 列的数据
  - error: 错误信息

理论基础:

公式:

[源码](../cal/rv.go)
