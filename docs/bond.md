<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# bond

[API 索引](README.md) · [Go 源码](../bond) · [维护说明](maintenance.md)

## 目录

- [`BondBuyBackHistEM`](#bondbuybackhistem)
- [`BondCBAdjLogsJSL`](#bondcbadjlogsjsl)
- [`BondCBIndexJSL`](#bondcbindexjsl)
- [`BondCBJSL`](#bondcbjsl)
- [`BondCBProfileSina`](#bondcbprofilesina)
- [`BondCBRedeemJSL`](#bondcbredeemjsl)
- [`BondCBSummarySina`](#bondcbsummarysina)
- [`BondCashSummarySSE`](#bondcashsummarysse)
- [`BondChinaCloseReturn`](#bondchinaclosereturn)
- [`BondChinaYield`](#bondchinayield)
- [`BondCompositeIndexCBond`](#bondcompositeindexcbond)
- [`BondCorporateIssueCninfo`](#bondcorporateissuecninfo)
- [`BondCovComparison`](#bondcovcomparison)
- [`BondCovIssueCninfo`](#bondcovissuecninfo)
- [`BondCovStockIssueCninfo`](#bondcovstockissuecninfo)
- [`BondDealSummarySSE`](#bonddealsummarysse)
- [`BondDebtNAFMII`](#bonddebtnafmii)
- [`BondInfoCm`](#bondinfocm)
- [`BondInfoCmQuery`](#bondinfocmquery)
- [`BondInfoDetailCm`](#bondinfodetailcm)
- [`BondLocalGovernmentIssueCninfo`](#bondlocalgovernmentissuecninfo)
- [`BondNewCompositeIndexCBond`](#bondnewcompositeindexcbond)
- [`BondSHBuyBackEM`](#bondshbuybackem)
- [`BondSZBuyBackEM`](#bondszbuybackem)
- [`BondSpotDeal`](#bondspotdeal)
- [`BondSpotQuote`](#bondspotquote)
- [`BondTreasureIssueCninfo`](#bondtreasureissuecninfo)
- [`BondZHCovInfoTHS`](#bondzhcovinfoths)
- [`BondZHHSDaily`](#bondzhhsdaily)
- [`BondZHHSSpot`](#bondzhhsspot)
- [`BondZHUSRate`](#bondzhusrate)
- [`BondZhCov`](#bondzhcov)
- [`BondZhCovInfo`](#bondzhcovinfo)
- [`BondZhCovInfoThs`](#bondzhcovinfoths)
- [`BondZhCovValueAnalysis`](#bondzhcovvalueanalysis)
- [`BondZhHsCovDaily`](#bondzhhscovdaily)
- [`BondZhHsCovMin`](#bondzhhscovmin)
- [`BondZhHsCovPreMin`](#bondzhhscovpremin)
- [`BondZhHsCovSpot`](#bondzhhscovspot)
- [`BondZhUsRate`](#bondzhusrate)
- [`MacroChinaBondPublic`](#macrochinabondpublic)
- [`MacroChinaSwapRate`](#macrochinaswaprate)

<a id="bondbuybackhistem"></a>

## BondBuyBackHistEM

```go
func BondBuyBackHistEM(symbol string) (dataframe.DataFrame, error)
```

BondBuyBackHistEM 质押式回购历史数据

获取东方财富网质押式回购历史K线数据

参数:

  - symbol: 质押式回购代码，如 "204001"(上证) 或 "131810"(深证)

返回:

  - dataframe.DataFrame: 包含历史K线数据
  - error: 错误信息

数据源: [https://quote.eastmoney.com/center/gridlist.html#bond\_sh\_buyback](https://quote.eastmoney.com/center/gridlist.html#bond_sh_buyback)

[源码](../bond/bond_buy_back_em.go)

<a id="bondcbadjlogsjsl"></a>

## BondCBAdjLogsJSL

```go
func BondCBAdjLogsJSL(symbol string) (dataframe.DataFrame, error)
```

BondCBAdjLogsJSL 集思录可转债转股价调整记录

获取集思录网站的可转债转股价调整记录

参数:

  - symbol: 可转债代码，如 "128013"

返回:

  - dataframe.DataFrame: 包含转股价调整记录，如果没有记录则返回空 DataFrame
  - error: 错误信息

数据源: [https://www.jisilu.cn/data/cbnew/#cb](https://www.jisilu.cn/data/cbnew/#cb)

[源码](../bond/bond_jsl.go)

<a id="bondcbindexjsl"></a>

## BondCBIndexJSL

```go
func BondCBIndexJSL() (dataframe.DataFrame, error)
```

BondCBIndexJSL 集思录可转债等权指数

参数:

返回:

  - dataframe.DataFrame: 包含集思录可转债等权指数历史数据
  - error: 错误信息

数据源: [https://www.jisilu.cn/web/data/cb/index](https://www.jisilu.cn/web/data/cb/index)

[源码](../bond/convertible.go)

<a id="bondcbjsl"></a>

## BondCBJSL

```go
func BondCBJSL(cookie string) (dataframe.DataFrame, error)
```

BondCBJSL 集思录可转债列表

获取集思录网站的可转债列表数据，包括现价、涨跌幅、转股价值等信息

参数:

  - cookie: 可选的浏览器 cookie，默认为空

返回:

  - dataframe.DataFrame: 包含可转债列表数据
  - error: 错误信息

数据源: [https://www.jisilu.cn/data/cbnew/#cb](https://www.jisilu.cn/data/cbnew/#cb)

[源码](../bond/bond_jsl.go)

<a id="bondcbprofilesina"></a>

## BondCBProfileSina

```go
func BondCBProfileSina(symbol string) (dataframe.DataFrame, error)
```

BondCBProfileSina 新浪财经可转债详情资料

获取新浪财经网站的可转债详情资料

参数:

  - symbol: 带市场标识的转债代码，如 "sz128039"

返回:

  - dataframe.DataFrame: 包含可转债详情资料
  - error: 错误信息

数据源: [https://money.finance.sina.com.cn/bond/info/sz128039.html](https://money.finance.sina.com.cn/bond/info/sz128039.html)

[源码](../bond/bond_sina.go)

<a id="bondcbredeemjsl"></a>

## BondCBRedeemJSL

```go
func BondCBRedeemJSL() (dataframe.DataFrame, error)
```

BondCBRedeemJSL 集思录可转债强赎数据

获取集思录网站的可转债强赎数据，包括强赎触发价、强赎状态等信息

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含可转债强赎数据
  - error: 错误信息

数据源: [https://www.jisilu.cn/data/cbnew/#redeem](https://www.jisilu.cn/data/cbnew/#redeem)

[源码](../bond/bond_jsl.go)

<a id="bondcbsummarysina"></a>

## BondCBSummarySina

```go
func BondCBSummarySina(symbol string) (dataframe.DataFrame, error)
```

BondCBSummarySina 新浪财经可转债债券概况

获取新浪财经网站的可转债债券概况

参数:

  - symbol: 带市场标识的转债代码，如 "sh155255"

返回:

  - dataframe.DataFrame: 包含可转债债券概况
  - error: 错误信息

数据源: [https://money.finance.sina.com.cn/bond/quotes/sh155255.html](https://money.finance.sina.com.cn/bond/quotes/sh155255.html)

[源码](../bond/bond_sina.go)

<a id="bondcashsummarysse"></a>

## BondCashSummarySSE

```go
func BondCashSummarySSE(date string) (dataframe.DataFrame, error)
```

BondCashSummarySSE 上交所债券现券汇总

获取上登债券信息网的债券现券市场概览数据

参数:

  - date: 指定日期，格式: "20210111"

返回:

  - dataframe.DataFrame: 包含债券现券汇总数据
  - error: 错误信息

数据源: [http://bond.sse.com.cn/data/statistics/overview/bondow/](http://bond.sse.com.cn/data/statistics/overview/bondow/)

[源码](../bond/bond_summary.go)

<a id="bondchinaclosereturn"></a>

## BondChinaCloseReturn

```go
func BondChinaCloseReturn(symbol, period, startDate, endDate string) (dataframe.DataFrame, error)
```

BondChinaCloseReturn 收盘收益率曲线历史数据

获取中国外汇交易中心的收盘收益率曲线历史数据

参数:

  - symbol: 债券类型，如 "国债", "同业存单(AAA)" 等
  - period: 期限间隔，可选值: "0.1", "0.5", "1"
  - startDate: 开始日期，格式: "20231101"
  - endDate: 结束日期，格式: "20231101"（结束日期和开始日期不要超过1个月）

返回:

  - dataframe.DataFrame: 包含收益率曲线历史数据
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/bkcurvclosedyhis/?bondType=CYCC000&reference=1](https://www.chinamoney.com.cn/chinese/bkcurvclosedyhis/?bondType=CYCC000&reference=1)

[源码](../bond/bond_china_money.go)

<a id="bondchinayield"></a>

## BondChinaYield

```go
func BondChinaYield(startDate, endDate string) (dataframe.DataFrame, error)
```

BondChinaYield 中国债券信息网-国债及其他债券收益率曲线

获取中国债券信息网的国债及其他债券收益率曲线数据 注意: endDate - startDate 应该小于一年

参数:

  - startDate: 开始日期，格式: "20200204"
  - endDate: 结束日期，格式: "20210124"

返回:

  - dataframe.DataFrame: 包含收益率曲线数据
  - error: 错误信息

数据源: [https://yield.chinabond.com.cn/cbweb-pbc-web/pbc/historyQuery](https://yield.chinabond.com.cn/cbweb-pbc-web/pbc/historyQuery)

[源码](../bond/bond_china.go)

<a id="bondcompositeindexcbond"></a>

## BondCompositeIndexCBond

```go
func BondCompositeIndexCBond(indicator, period string) (dataframe.DataFrame, error)
```

BondCompositeIndexCBond 中债综合指数

获取中国债券信息网的中债综合指数数据

参数:

  - indicator: 指标类型，可选值见 indicatorMap
  - period: 期限类型，可选值见 periodMap

返回:

  - dataframe.DataFrame: 包含指数历史数据
  - error: 错误信息

数据源: [https://yield.chinabond.com.cn/cbweb-mn/indices/single\_index\_query](https://yield.chinabond.com.cn/cbweb-mn/indices/single_index_query)

[源码](../bond/bond_cbond.go)

<a id="bondcorporateissuecninfo"></a>

## BondCorporateIssueCninfo

```go
func BondCorporateIssueCninfo(startDate, endDate string) (dataframe.DataFrame, error)
```

BondCorporateIssueCninfo 巨潮资讯-数据中心-专题统计-债券报表-债券发行-企业债发行

参数:

  - startDate: 开始统计时间，格式 "20210911"
  - endDate: 结束统计时间，格式 "20211110"

返回:

  - dataframe.DataFrame: 企业债发行数据
  - error: 错误信息

数据源: [http://webapi.cninfo.com.cn/#/thematicStatistics](http://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../bond/bond_issue_cninfo.go)

<a id="bondcovcomparison"></a>

## BondCovComparison

```go
func BondCovComparison() ([]BondCovComparisonItem, error)
```

BondCovComparison 东方财富网-行情中心-债券市场-可转债比价表 [https://quote.eastmoney.com/center/fullscreenlist.html#convertible\_comparison](https://quote.eastmoney.com/center/fullscreenlist.html#convertible_comparison)

[源码](../bond/bond_zh_cov.go)

<a id="bondcovissuecninfo"></a>

## BondCovIssueCninfo

```go
func BondCovIssueCninfo(startDate, endDate string) (dataframe.DataFrame, error)
```

BondCovIssueCninfo 巨潮资讯-数据中心-专题统计-债券报表-债券发行-可转债发行

参数:

  - startDate: 开始统计时间，格式 "20210913"
  - endDate: 结束统计时间，格式 "20211112"

返回:

  - dataframe.DataFrame: 可转债发行数据
  - error: 错误信息

数据源: [http://webapi.cninfo.com.cn/#/thematicStatistics](http://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../bond/bond_issue_cninfo.go)

<a id="bondcovstockissuecninfo"></a>

## BondCovStockIssueCninfo

```go
func BondCovStockIssueCninfo() (dataframe.DataFrame, error)
```

BondCovStockIssueCninfo 巨潮资讯-数据中心-专题统计-债券报表-债券发行-可转债转股

返回:

  - dataframe.DataFrame: 可转债转股数据
  - error: 错误信息

数据源: [http://webapi.cninfo.com.cn/#/thematicStatistics](http://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../bond/bond_issue_cninfo.go)

<a id="bonddealsummarysse"></a>

## BondDealSummarySSE

```go
func BondDealSummarySSE(date string) (dataframe.DataFrame, error)
```

BondDealSummarySSE 上交所债券成交汇总

获取上登债券信息网的债券成交概览数据

参数:

  - date: 指定日期，格式: "20210104"

返回:

  - dataframe.DataFrame: 包含债券成交汇总数据
  - error: 错误信息

数据源: [http://bond.sse.com.cn/data/statistics/overview/turnover/](http://bond.sse.com.cn/data/statistics/overview/turnover/)

[源码](../bond/bond_summary.go)

<a id="bonddebtnafmii"></a>

## BondDebtNAFMII

```go
func BondDebtNAFMII(page string) (dataframe.DataFrame, error)
```

BondDebtNAFMII 银行间市场债务融资工具

获取中国银行间市场交易商协会的债务融资工具注册信息

参数:

  - page: 页码，如 "1"

返回:

  - dataframe.DataFrame: 包含债务融资工具注册信息
  - error: 错误信息

数据源: [http://zhuce.nafmii.org.cn/fans/publicQuery/manager](http://zhuce.nafmii.org.cn/fans/publicQuery/manager)

[源码](../bond/bond_nafmii.go)

<a id="bondinfocm"></a>

## BondInfoCm

```go
func BondInfoCm(bondName, bondCode, bondIssue, bondType, couponType, issueYear, underwriter, grade string) (dataframe.DataFrame, error)
```

BondInfoCm 中国外汇交易中心暨全国银行间同业拆借中心-数据-债券信息-信息查询

参数:

  - bondName: 债券名称
  - bondCode: 债券代码
  - bondIssue: 发行人/受托机构
  - bondType: 债券类型
  - couponType: 息票类型
  - issueYear: 发行年份
  - underwriter: 主承销商
  - grade: 评级等级

返回:

  - dataframe.DataFrame: 信息查询结果
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/scsjzqxx/](https://www.chinamoney.com.cn/chinese/scsjzqxx/)

[源码](../bond/bond_info_cm.go)

<a id="bondinfocmquery"></a>

## BondInfoCmQuery

```go
func BondInfoCmQuery(symbol string) (dataframe.DataFrame, error)
```

BondInfoCmQuery 中国外汇交易中心暨全国银行间同业拆借中心-查询相关指标的参数

参数:

  - symbol: 查询类型，可选 {"主承销商", "债券类型", "息票类型", "发行年份", "评级等级"}

返回:

  - dataframe.DataFrame: 包含 name 和 code 两列
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/scsjzqxx/](https://www.chinamoney.com.cn/chinese/scsjzqxx/)

[源码](../bond/bond_info_cm.go)

<a id="bondinfodetailcm"></a>

## BondInfoDetailCm

```go
func BondInfoDetailCm(symbol string) (dataframe.DataFrame, error)
```

BondInfoDetailCm 中国外汇交易中心暨全国银行间同业拆借中心-数据-债券信息-信息查询-债券详情

参数:

  - symbol: 债券简称

返回:

  - dataframe.DataFrame: 债券详情，包含 name 和 value 两列
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/zqjc/?bondDefinedCode=xxx](https://www.chinamoney.com.cn/chinese/zqjc/?bondDefinedCode=xxx)

[源码](../bond/bond_info_cm.go)

<a id="bondlocalgovernmentissuecninfo"></a>

## BondLocalGovernmentIssueCninfo

```go
func BondLocalGovernmentIssueCninfo(startDate, endDate string) (dataframe.DataFrame, error)
```

BondLocalGovernmentIssueCninfo 巨潮资讯-数据中心-专题统计-债券报表-债券发行-地方债发行

参数:

  - startDate: 开始统计时间，格式 "20210911"
  - endDate: 结束统计时间，格式 "20211110"

返回:

  - dataframe.DataFrame: 地方债发行数据
  - error: 错误信息

数据源: [http://webapi.cninfo.com.cn/#/thematicStatistics](http://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../bond/bond_issue_cninfo.go)

<a id="bondnewcompositeindexcbond"></a>

## BondNewCompositeIndexCBond

```go
func BondNewCompositeIndexCBond(indicator, period string) (dataframe.DataFrame, error)
```

BondNewCompositeIndexCBond 中债新综合指数

获取中国债券信息网的中债新综合指数数据

参数:

  - indicator: 指标类型，可选值见 indicatorMap
  - period: 期限类型，可选值见 periodMap

返回:

  - dataframe.DataFrame: 包含指数历史数据
  - error: 错误信息

数据源: [https://yield.chinabond.com.cn/cbweb-mn/indices/single\_index\_query](https://yield.chinabond.com.cn/cbweb-mn/indices/single_index_query)

[源码](../bond/bond_cbond.go)

<a id="bondshbuybackem"></a>

## BondSHBuyBackEM

```go
func BondSHBuyBackEM() (dataframe.DataFrame, error)
```

BondSHBuyBackEM 上证质押式回购

获取东方财富网上证质押式回购实时行情数据

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含上证质押式回购行情数据
  - error: 错误信息

数据源: [https://quote.eastmoney.com/center/gridlist.html#bond\_sh\_buyback](https://quote.eastmoney.com/center/gridlist.html#bond_sh_buyback)

[源码](../bond/bond_buy_back_em.go)

<a id="bondszbuybackem"></a>

## BondSZBuyBackEM

```go
func BondSZBuyBackEM() (dataframe.DataFrame, error)
```

BondSZBuyBackEM 深证质押式回购

获取东方财富网深证质押式回购实时行情数据

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含深证质押式回购行情数据
  - error: 错误信息

数据源: [https://quote.eastmoney.com/center/gridlist.html#bond\_sz\_buyback](https://quote.eastmoney.com/center/gridlist.html#bond_sz_buyback)

[源码](../bond/bond_buy_back_em.go)

<a id="bondspotdeal"></a>

## BondSpotDeal

```go
func BondSpotDeal() (dataframe.DataFrame, error)
```

BondSpotDeal 中国外汇交易中心-现券市场成交行情

获取中国外汇交易中心暨全国银行间同业拆借中心的现券市场成交行情数据

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含成交行情数据
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/mkdatabond/](https://www.chinamoney.com.cn/chinese/mkdatabond/)

[源码](../bond/bond_china.go)

<a id="bondspotquote"></a>

## BondSpotQuote

```go
func BondSpotQuote() (dataframe.DataFrame, error)
```

BondSpotQuote 中国外汇交易中心-现券市场做市报价

获取中国外汇交易中心暨全国银行间同业拆借中心的现券市场做市报价数据

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含做市报价数据
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/mkdatabond/](https://www.chinamoney.com.cn/chinese/mkdatabond/)

[源码](../bond/bond_china.go)

<a id="bondtreasureissuecninfo"></a>

## BondTreasureIssueCninfo

```go
func BondTreasureIssueCninfo(startDate, endDate string) (dataframe.DataFrame, error)
```

BondTreasureIssueCninfo 巨潮资讯-数据中心-专题统计-债券报表-债券发行-国债发行

参数:

  - startDate: 开始统计时间，格式 "20210910"
  - endDate: 结束统计时间，格式 "20211109"

返回:

  - dataframe.DataFrame: 国债发行数据
  - error: 错误信息

数据源: [http://webapi.cninfo.com.cn/#/thematicStatistics](http://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../bond/bond_issue_cninfo.go)

<a id="bondzhcovinfoths"></a>

## BondZHCovInfoTHS

```go
func BondZHCovInfoTHS() (dataframe.DataFrame, error)
```

BondZHCovInfoTHS 同花顺可转债数据

获取同花顺数据中心的可转债信息

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含可转债数据
  - error: 错误信息

数据源: [https://data.10jqka.com.cn/ipo/bond/](https://data.10jqka.com.cn/ipo/bond/)

[源码](../bond/bond_ths.go)

<a id="bondzhhsdaily"></a>

## BondZHHSDaily

```go
func BondZHHSDaily(symbol string) (dataframe.DataFrame, error)
```

BondZHHSDaily 新浪财经-债券-沪深债券-历史行情数据

获取指定沪深债券代码的日K线数据（大量抓取容易封IP）

参数:

  - symbol: 沪深债券代码，如 "sh010107"

返回:

  - dataframe.DataFrame: 包含日K线数据
  - error: 错误信息

数据源: [https://vip.stock.finance.sina.com.cn/mkt/#hs\_z](https://vip.stock.finance.sina.com.cn/mkt/#hs_z)

[源码](../bond/bond_zh_sina.go)

<a id="bondzhhsspot"></a>

## BondZHHSSpot

```go
func BondZHHSSpot(startPage, endPage string) (dataframe.DataFrame, error)
```

BondZHHSSpot 新浪财经-债券-沪深债券-实时行情数据

获取沪深债券在当前时刻的实时行情数据（大量抓取容易封IP）

参数:

  - startPage: 分页起始页，如 "1"
  - endPage: 分页结束页，如 "10"

返回:

  - dataframe.DataFrame: 包含实时行情数据
  - error: 错误信息

数据源: [https://vip.stock.finance.sina.com.cn/mkt/#hs\_z](https://vip.stock.finance.sina.com.cn/mkt/#hs_z)

[源码](../bond/bond_zh_sina.go)

<a id="bondzhusrate"></a>

## BondZHUSRate

```go
func BondZHUSRate(startDate string) (dataframe.DataFrame, error)
```

BondZHUSRate 中美国债收益率

参数:

  - startDate: 开始统计时间，格式: "19901219"

返回:

  - dataframe.DataFrame: 包含中美国债收益率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/zmgzsyl.html](https://data.eastmoney.com/cjsj/zmgzsyl.html)

[源码](../bond/other.go)

<a id="bondzhcov"></a>

## BondZhCov

```go
func BondZhCov() ([]BondZhCovItem, error)
```

BondZhCov 东方财富网-数据中心-新股数据-可转债数据 [https://data.eastmoney.com/kzz/default.html](https://data.eastmoney.com/kzz/default.html)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhcovinfo"></a>

## BondZhCovInfo

```go
func BondZhCovInfo(symbol, indicator string) ([]map[string]interface{}, error)
```

BondZhCovInfo 东方财富网-数据中心-新股数据-可转债详情 symbol: 可转债代码，如 "123121" indicator: 指标类型，可选 {"基本信息", "中签号", "筹资用途", "重要日期"} [https://data.eastmoney.com/kzz/detail/123121.html](https://data.eastmoney.com/kzz/detail/123121.html)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhcovinfoths"></a>

## BondZhCovInfoThs

```go
func BondZhCovInfoThs() ([]BondZhCovInfoThsItem, error)
```

BondZhCovInfoThs 同花顺-数据中心-可转债 [https://data.10jqka.com.cn/ipo/bond/](https://data.10jqka.com.cn/ipo/bond/)

[源码](../bond/bond_cb_ths.go)

<a id="bondzhcovvalueanalysis"></a>

## BondZhCovValueAnalysis

```go
func BondZhCovValueAnalysis(symbol string) ([]BondZhCovValueAnalysisItem, error)
```

BondZhCovValueAnalysis 东方财富网-数据中心-新股数据-可转债数据-价值分析-溢价率分析 symbol: 可转债代码，如 "113527" [https://data.eastmoney.com/kzz/detail/113527.html](https://data.eastmoney.com/kzz/detail/113527.html)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhhscovdaily"></a>

## BondZhHsCovDaily

```go
func BondZhHsCovDaily(symbol string) ([]BondZhHsCovDailyItem, error)
```

BondZhHsCovDaily 新浪财经-债券-沪深可转债的历史行情数据 symbol: 沪深可转债代码，如 "sh010107" [https://vip.stock.finance.sina.com.cn/mkt/#hskzz\_z](https://vip.stock.finance.sina.com.cn/mkt/#hskzz_z)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhhscovmin"></a>

## BondZhHsCovMin

```go
func BondZhHsCovMin(symbol, period, adjust, startDate, endDate string) ([]BondZhHsCovMinItem, error)
```

BondZhHsCovMin 东方财富网-可转债-分时行情 symbol: 转债代码，如 "sz128039" period: K线周期，可选 {"1", "5", "15", "30", "60"} adjust: 复权类型，可选 {"", "qfq", "hfq"} startDate: 开始日期，如 "1979-09-01 09:32:00" endDate: 结束日期，如 "2222-01-01 09:32:00" [https://quote.eastmoney.com/concept/sz128039.html](https://quote.eastmoney.com/concept/sz128039.html)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhhscovpremin"></a>

## BondZhHsCovPreMin

```go
func BondZhHsCovPreMin(symbol string) ([]BondZhHsCovMinItem, error)
```

BondZhHsCovPreMin 东方财富网-可转债-分时行情-盘前 symbol: 转债代码，如 "sh113570" [https://quote.eastmoney.com/concept/sz128039.html](https://quote.eastmoney.com/concept/sz128039.html)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhhscovspot"></a>

## BondZhHsCovSpot

```go
func BondZhHsCovSpot() ([]BondZhHsCovSpotItem, error)
```

BondZhHsCovSpot 新浪财经-债券-沪深可转债的实时行情数据 [https://vip.stock.finance.sina.com.cn/mkt/#hskzz\_z](https://vip.stock.finance.sina.com.cn/mkt/#hskzz_z)

[源码](../bond/bond_zh_cov.go)

<a id="bondzhusrate"></a>

## BondZhUsRate

```go
func BondZhUsRate(startDate string) ([]BondZhUsRateItem, error)
```

BondZhUsRate 东方财富网-数据中心-经济数据-中美国债收益率 startDate: 开始统计时间，格式 "19901219"

[源码](../bond/bond_em.go)

<a id="macrochinabondpublic"></a>

## MacroChinaBondPublic

```go
func MacroChinaBondPublic() (dataframe.DataFrame, error)
```

MacroChinaBondPublic 中国-债券信息披露-债券发行

获取中国外汇交易中心的债券发行信息

参数:

  - 无

返回:

  - dataframe.DataFrame: 包含债券发行信息
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/xzjfx/](https://www.chinamoney.com.cn/chinese/xzjfx/)

[源码](../bond/bond_china_money.go)

<a id="macrochinaswaprate"></a>

## MacroChinaSwapRate

```go
func MacroChinaSwapRate(startDate, endDate string) (dataframe.DataFrame, error)
```

MacroChinaSwapRate FR007利率互换曲线历史数据

获取FR007利率互换曲线历史数据（只能获取近一年的数据）

参数:

  - startDate: 开始日期，格式: "20231101"
  - endDate: 结束日期，格式: "20231204"（开始和结束日期不得超过一个月）

返回:

  - dataframe.DataFrame: 包含FR007利率互换曲线历史数据
  - error: 错误信息

数据源: [https://www.chinamoney.com.cn/chinese/bkcurvfxhis/?cfgItemType=72&curveType=FR007](https://www.chinamoney.com.cn/chinese/bkcurvfxhis/?cfgItemType=72&curveType=FR007)

[源码](../bond/bond_china_money.go)
