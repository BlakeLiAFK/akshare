<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# article

[API 索引](README.md) · [Go 源码](../article) · [维护说明](maintenance.md)

## 目录

- [`ArticleEPUIndex`](#articleepuindex)
- [`ArticleFFCRR`](#articleffcrr)
- [`ArticleOmanRV`](#articleomanrv)
- [`ArticleOmanRVShort`](#articleomanrvshort)
- [`ArticleRlabRV`](#articlerlabrv)
- [`FredMD`](#fredmd)
- [`FredQD`](#fredqd)

<a id="articleepuindex"></a>

## ArticleEPUIndex

```go
func ArticleEPUIndex(symbol string) (dataframe.DataFrame, error)
```

ArticleEPUIndex 获取主要国家和地区的经济政策不确定性(EPU)指数

参数:

  - symbol: 国家或地区名称，如 "China", "USA", "Europe" 等

返回:

  - dataframe.DataFrame: EPU指数数据
  - error: 错误信息

数据源: [https://www.policyuncertainty.com/](https://www.policyuncertainty.com/)

[源码](../article/epu_index.go)

<a id="articleffcrr"></a>

## ArticleFFCRR

```go
func ArticleFFCRR() (dataframe.DataFrame, error)
```

ArticleFFCRR 获取 Fama-French Current Research Returns 多因子数据

返回:

  - dataframe.DataFrame: Fama-French多因子模型数据
  - error: 错误信息

数据源: [https://mba.tuck.dartmouth.edu/pages/faculty/ken.french/data\_library.html](https://mba.tuck.dartmouth.edu/pages/faculty/ken.french/data_library.html)

[源码](../article/ff_factor.go)

<a id="articleomanrv"></a>

## ArticleOmanRV

```go
func ArticleOmanRV(symbol, index string) (dataframe.DataFrame, error)
```

ArticleOmanRV 获取 Oxford-Man 已实现波动率数据

参数:

  - symbol: 指数代码，如 "FTSE"
  - index: 指标代码，如 "rk\_th2"

返回:

  - dataframe.DataFrame: 包含日期和波动率数据的 DataFrame
  - error: 错误信息

数据源: [https://realized.oxford-man.ox.ac.uk](https://realized.oxford-man.ox.ac.uk)

[源码](../article/risk_rv.go)

<a id="articleomanrvshort"></a>

## ArticleOmanRVShort

```go
func ArticleOmanRVShort(symbol string) (dataframe.DataFrame, error)
```

ArticleOmanRVShort 获取 Oxford-Man 简化版已实现波动率数据

参数:

  - symbol: 指数代码，如 "FTSE", "GDAXI", "RUT", "SPX", "STOXX50E", "SSEC", "N225"

返回:

  - dataframe.DataFrame: 包含日期和波动率数据的 DataFrame
  - error: 错误信息

数据源: [https://realized.oxford-man.ox.ac.uk](https://realized.oxford-man.ox.ac.uk)

[源码](../article/risk_rv.go)

<a id="articlerlabrv"></a>

## ArticleRlabRV

```go
func ArticleRlabRV(symbol string) (dataframe.DataFrame, error)
```

ArticleRlabRV 获取 Risk-Lab 已实现波动率数据

参数:

  - symbol: 指数代码，如 "39693"

返回:

  - dataframe.DataFrame: 包含日期和波动率数据的 DataFrame
  - error: 错误信息

数据源: [https://dachxiu.chicagobooth.edu/](https://dachxiu.chicagobooth.edu/)

[源码](../article/risk_rv.go)

<a id="fredmd"></a>

## FredMD

```go
func FredMD(date string) (dataframe.DataFrame, error)
```

FredMD 获取FRED-MD月度宏观经济数据集

参数:

  - date: 日期字符串，格式如 "2020-01" 或 "2020-03"

返回:

  - dataframe.DataFrame: FRED-MD月度数据
  - error: 错误信息

数据源: [https://research.stlouisfed.org/](https://research.stlouisfed.org/)

[源码](../article/fred_md.go)

<a id="fredqd"></a>

## FredQD

```go
func FredQD(date string) (dataframe.DataFrame, error)
```

FredQD 获取FRED-QD季度宏观经济数据集

参数:

  - date: 日期字符串，格式如 "2020-01" 或 "2020-03"

返回:

  - dataframe.DataFrame: FRED-QD季度数据
  - error: 错误信息

数据源: [https://research.stlouisfed.org/](https://research.stlouisfed.org/)

[源码](../article/fred_md.go)
