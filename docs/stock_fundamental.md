<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# stock_fundamental

[API 索引](README.md) · [Go 源码](../stock_fundamental) · [维护说明](maintenance.md)

## 目录

- [`GetSupportedSymbolList`](#getsupportedsymbollist)
- [`StockAddStock`](#stockaddstock)
- [`StockCirculateStockHolder`](#stockcirculatestockholder)
- [`StockFinancialAbstract`](#stockfinancialabstract)
- [`StockFinancialAbstractNewThs`](#stockfinancialabstractnewths)
- [`StockFinancialAbstractThs`](#stockfinancialabstractths)
- [`StockFinancialAnalysisIndicatorEm`](#stockfinancialanalysisindicatorem)
- [`StockFinancialBenefitNewThs`](#stockfinancialbenefitnewths)
- [`StockFinancialBenefitThs`](#stockfinancialbenefitths)
- [`StockFinancialCashNewThs`](#stockfinancialcashnewths)
- [`StockFinancialCashThs`](#stockfinancialcashths)
- [`StockFinancialDebtNewThs`](#stockfinancialdebtnewths)
- [`StockFinancialDebtThs`](#stockfinancialdebtths)
- [`StockFinancialHkAnalysisIndicatorEm`](#stockfinancialhkanalysisindicatorem)
- [`StockFinancialHkReportEm`](#stockfinancialhkreportem)
- [`StockFinancialReportSina`](#stockfinancialreportsina)
- [`StockFinancialUsAnalysisIndicatorEm`](#stockfinancialusanalysisindicatorem)
- [`StockFinancialUsReportEm`](#stockfinancialusreportem)
- [`StockFundStockHolder`](#stockfundstockholder)
- [`StockHistoryDividend`](#stockhistorydividend)
- [`StockHistoryDividendDetail`](#stockhistorydividenddetail)
- [`StockHkProfitForecastEt`](#stockhkprofitforecastet)
- [`StockIndividualBasicInfoHkXq`](#stockindividualbasicinfohkxq)
- [`StockIndividualBasicInfoUsXq`](#stockindividualbasicinfousxq)
- [`StockIndividualBasicInfoXq`](#stockindividualbasicinfoxq)
- [`StockInstituteHold`](#stockinstitutehold)
- [`StockInstituteHoldDetail`](#stockinstituteholddetail)
- [`StockInstituteRecommend`](#stockinstituterecommend)
- [`StockInstituteRecommendDetail`](#stockinstituterecommenddetail)
- [`StockIpoDeclareEm`](#stockipodeclareem)
- [`StockIpoInfo`](#stockipoinfo)
- [`StockIpoReviewEm`](#stockiporeviewem)
- [`StockIpoTutorEm`](#stockipotutorem)
- [`StockKcbSse`](#stockkcbsse)
- [`StockMainStockHolder`](#stockmainstockholder)
- [`StockManagementChangeThs`](#stockmanagementchangeths)
- [`StockNoticeReport`](#stocknoticereport)
- [`StockProfitForecastEm`](#stockprofitforecastem)
- [`StockProfitForecastThs`](#stockprofitforecastths)
- [`StockProfitForecastThsDetail`](#stockprofitforecastthsdetail)
- [`StockRegisterAllEm`](#stockregisterallem)
- [`StockRegisterBj`](#stockregisterbj)
- [`StockRegisterCyb`](#stockregistercyb)
- [`StockRegisterDb`](#stockregisterdb)
- [`StockRegisterKcb`](#stockregisterkcb)
- [`StockRegisterSh`](#stockregistersh)
- [`StockRegisterSz`](#stockregistersz)
- [`StockRestrictedReleaseDetailEm`](#stockrestrictedreleasedetailem)
- [`StockRestrictedReleaseQueueEm`](#stockrestrictedreleasequeueem)
- [`StockRestrictedReleaseStockholderEm`](#stockrestrictedreleasestockholderem)
- [`StockRestrictedReleaseSummaryEm`](#stockrestrictedreleasesummaryem)
- [`StockShareholderChangeThs`](#stockshareholderchangeths)
- [`StockZhAGbjgEm`](#stockzhagbjgem)
- [`StockZygcEm`](#stockzygcem)
- [`StockZyjsThs`](#stockzyjsths)

<a id="getsupportedsymbollist"></a>

## GetSupportedSymbolList

```go
func GetSupportedSymbolList() []string
```

GetSupportedSymbolList 获取支持的symbol列表

[源码](../stock_fundamental/stock_fundamental_restricted_em.go)

<a id="stockaddstock"></a>

## StockAddStock

```go
func StockAddStock(symbol string) (dataframe.DataFrame, error)
```

StockAddStock 增发股票

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockcirculatestockholder"></a>

## StockCirculateStockHolder

```go
func StockCirculateStockHolder(symbol string) (dataframe.DataFrame, error)
```

StockCirculateStockHolder 流通股股东

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockfinancialabstract"></a>

## StockFinancialAbstract

```go
func StockFinancialAbstract(symbol string) (dataframe.DataFrame, error)
```

StockFinancialAbstract 新浪财经-财务报表-关键指标

获取指定股票的关键财务指标摘要

参数:

  - symbol: 股票代码，如 "600004"（不带市场前缀）

返回:

  - dataframe.DataFrame: 关键财务指标，包含常用指标、每股指标、盈利能力等分类
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockfinancialabstractnewths"></a>

## StockFinancialAbstractNewThs

```go
func StockFinancialAbstractNewThs(symbol, indicator string) ([]StockFinancialThsItem, error)
```

StockFinancialAbstractNewThs 同花顺-财务指标-重要指标（新版API） symbol: 股票代码 indicator: 指标类型，可选 "按报告期", "一季度", "二季度", "三季度", "四季度", "按年度"

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialabstractths"></a>

## StockFinancialAbstractThs

```go
func StockFinancialAbstractThs(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialAbstractThs 同花顺-财务指标-主要指标（旧版） symbol: 股票代码 indicator: 指标类型，可选 "按报告期", "按年度", "按单季度"

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialanalysisindicatorem"></a>

## StockFinancialAnalysisIndicatorEm

```go
func StockFinancialAnalysisIndicatorEm(symbol, indicator string) ([]StockFinancialAnalysisIndicatorEmItem, error)
```

StockFinancialAnalysisIndicatorEm 东方财富-A股-财务分析-主要指标

获取指定股票的财务分析指标

参数:

  - symbol: 股票代码（带市场标识），如 "301389.SZ" 或 "600000.SH"
  - indicator: 数据类型，"按报告期" 或 "按单季度"

返回:

  - \[]StockFinancialAnalysisIndicatorEm: 财务分析指标列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockfinancialbenefitnewths"></a>

## StockFinancialBenefitNewThs

```go
func StockFinancialBenefitNewThs(symbol, indicator string) ([]StockFinancialThsItem, error)
```

StockFinancialBenefitNewThs 同花顺-财务指标-利润表（新版API）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialbenefitths"></a>

## StockFinancialBenefitThs

```go
func StockFinancialBenefitThs(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialBenefitThs 同花顺-财务指标-利润表（旧版）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialcashnewths"></a>

## StockFinancialCashNewThs

```go
func StockFinancialCashNewThs(symbol, indicator string) ([]StockFinancialThsItem, error)
```

StockFinancialCashNewThs 同花顺-财务指标-现金流量表（新版API）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialcashths"></a>

## StockFinancialCashThs

```go
func StockFinancialCashThs(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialCashThs 同花顺-财务指标-现金流量表（旧版）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialdebtnewths"></a>

## StockFinancialDebtNewThs

```go
func StockFinancialDebtNewThs(symbol, indicator string) ([]StockFinancialThsItem, error)
```

StockFinancialDebtNewThs 同花顺-财务指标-资产负债表（新版API）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialdebtths"></a>

## StockFinancialDebtThs

```go
func StockFinancialDebtThs(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialDebtThs 同花顺-财务指标-资产负债表（旧版）

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockfinancialhkanalysisindicatorem"></a>

## StockFinancialHkAnalysisIndicatorEm

```go
func StockFinancialHkAnalysisIndicatorEm(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialHkAnalysisIndicatorEm 东方财富-港股-财务分析-主要指标 symbol: 股票代码，如 "00700" indicator: 指标类型，可选 "年度", "报告期"

[源码](../stock_fundamental/stock_fundamental_finance_hk_em.go)

<a id="stockfinancialhkreportem"></a>

## StockFinancialHkReportEm

```go
func StockFinancialHkReportEm(stock, symbol, indicator string) ([]StockFinancialHkReportEmItem, error)
```

StockFinancialHkReportEm 东方财富-港股-财务报表-三大报表 stock: 股票代码，如 "00700" symbol: 报表类型，可选 "资产负债表", "利润表", "现金流量表" indicator: 指标类型，可选 "年度", "报告期"

[源码](../stock_fundamental/stock_fundamental_finance_hk_em.go)

<a id="stockfinancialreportsina"></a>

## StockFinancialReportSina

```go
func StockFinancialReportSina(stock, symbol string) (dataframe.DataFrame, error)
```

StockFinancialReportSina 新浪财经-财务报表-三大报表

获取指定股票的资产负债表、利润表或现金流量表数据

参数:

  - stock: 股票代码，如 "sh600600"（上海）或 "sz000001"（深圳）
  - symbol: 报表类型，可选值: "资产负债表", "利润表", "现金流量表"

返回:

  - dataframe.DataFrame: 财务报表数据，每行代表一个报告期
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockfinancialusanalysisindicatorem"></a>

## StockFinancialUsAnalysisIndicatorEm

```go
func StockFinancialUsAnalysisIndicatorEm(symbol, indicator string) ([]map[string]interface{}, error)
```

StockFinancialUsAnalysisIndicatorEm 东方财富-美股-财务分析-主要指标 symbol: 股票代码，如 "TSLA" indicator: 指标类型，可选 "年报", "单季报", "累计季报"

[源码](../stock_fundamental/stock_fundamental_finance_us_em.go)

<a id="stockfinancialusreportem"></a>

## StockFinancialUsReportEm

```go
func StockFinancialUsReportEm(stock, symbol, indicator string) ([]StockFinancialUsReportEmItem, error)
```

StockFinancialUsReportEm 东方财富-美股-财务分析-三大报表 stock: 股票代码，如 "TSLA" symbol: 报表类型，可选 "资产负债表", "综合损益表", "现金流量表" indicator: 指标类型，可选 "年报", "单季报", "累计季报"

[源码](../stock_fundamental/stock_fundamental_finance_us_em.go)

<a id="stockfundstockholder"></a>

## StockFundStockHolder

```go
func StockFundStockHolder(symbol string) ([]StockFundStockHolderItem, error)
```

StockFundStockHolder 新浪财经-股本股东-基金持股

获取指定股票的基金持股信息

参数:

  - symbol: 股票代码，如 "600004"

返回:

  - \[]StockFundStockHolder: 基金持股信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockhistorydividend"></a>

## StockHistoryDividend

```go
func StockHistoryDividend() ([]StockHistoryDividendItem, error)
```

StockHistoryDividend 新浪财经-历史分红

获取所有股票的历史分红数据

返回:

  - \[]StockHistoryDividend: 历史分红数据列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockhistorydividenddetail"></a>

## StockHistoryDividendDetail

```go
func StockHistoryDividendDetail(symbol, indicator, date string) ([]StockHistoryDividendDetailItem, error)
```

StockHistoryDividendDetail 新浪财经-分红配股详情

获取指定股票的分红或配股详情

参数:

  - symbol: 股票代码，如 "000002"
  - indicator: 类型，"分红" 或 "配股"
  - date: 具体日期（可选），如 "1994-12-24"，为空则返回所有记录

返回:

  - \[]StockHistoryDividendDetail: 分红配股详情列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockhkprofitforecastet"></a>

## StockHkProfitForecastEt

```go
func StockHkProfitForecastEt(symbol, indicator string) ([]map[string]interface{}, error)
```

StockHkProfitForecastEt 经济通-港股盈利预测

获取经济通网站的港股盈利预测数据，支持多种指标类型

参数:

  - symbol: 港股代码，如 "09999"
  - indicator: 指标类型，可选值:
  - "评级总览"
  - "去年度业绩表现"
  - "综合盈利预测"
  - "盈利预测概览"

返回:

  - \[]map\[string]interface{}: 盈利预测数据（动态列）
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_profit_forecast_hk_etnet.go)

<a id="stockindividualbasicinfohkxq"></a>

## StockIndividualBasicInfoHkXq

```go
func StockIndividualBasicInfoHkXq(symbol, token string) ([]StockIpoInfoItem, error)
```

StockIndividualBasicInfoHkXq 雪球-港股公司简介

获取雪球网站的港股公司简介数据

参数:

  - symbol: 港股代码，如 "02097"
  - token: 雪球 token，可选参数。如果为空，使用默认值

返回:

  - \[]StockIpoInfoItem: 公司简介数据，每个item包含字段名和值
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_basic_info_xq.go)

<a id="stockindividualbasicinfousxq"></a>

## StockIndividualBasicInfoUsXq

```go
func StockIndividualBasicInfoUsXq(symbol, token string) ([]StockIpoInfoItem, error)
```

StockIndividualBasicInfoUsXq 雪球-美股公司简介

获取雪球网站的美股公司简介数据

参数:

  - symbol: 美股代码，如 "NVDA"
  - token: 雪球 token，可选参数。如果为空，使用默认值

返回:

  - \[]StockIpoInfoItem: 公司简介数据，每个item包含字段名和值
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_basic_info_xq.go)

<a id="stockindividualbasicinfoxq"></a>

## StockIndividualBasicInfoXq

```go
func StockIndividualBasicInfoXq(symbol, token string) ([]StockIpoInfoItem, error)
```

StockIndividualBasicInfoXq 雪球-A股公司简介

获取雪球网站的A股公司简介数据

参数:

  - symbol: 股票代码，如 "SH601127"
  - token: 雪球 token，可选参数。如果为空，使用默认值

返回:

  - \[]StockIpoInfoItem: 公司简介数据，每个item包含字段名和值
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_basic_info_xq.go)

<a id="stockinstitutehold"></a>

## StockInstituteHold

```go
func StockInstituteHold(symbol string) ([]StockInstituteHoldItem, error)
```

StockInstituteHold 新浪财经-股票-机构持股一览表

获取指定报告期的机构持股一览表数据

参数:

  - symbol: 报告期代码，格式如 "20201"（2020年一季报）
  - 最后一位: {"一季报":1, "中报":2, "三季报":3, "年报":4}
  - 前四位: 年份

返回:

  - \[]StockInstituteHoldItem: 机构持股一览表数据
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_hold_sina.go)

<a id="stockinstituteholddetail"></a>

## StockInstituteHoldDetail

```go
func StockInstituteHoldDetail(stock, quarter string) ([]StockInstituteHoldDetailItem, error)
```

StockInstituteHoldDetail 新浪财经-股票-机构持股详情

获取指定股票和报告期的机构持股详情数据

参数:

  - stock: 股票代码，如 "600433"
  - quarter: 报告期代码，格式如 "20201"（2020年一季报）

返回:

  - \[]StockInstituteHoldDetailItem: 机构持股详情数据
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_hold_sina.go)

<a id="stockinstituterecommend"></a>

## StockInstituteRecommend

```go
func StockInstituteRecommend(symbol string) ([]map[string]string, error)
```

StockInstituteRecommend 新浪财经-机构推荐池 symbol: 推荐类型，可选 "最新投资评级", "上调评级股票", "下调评级股票", "股票综合评级", "首次评级股票", "目标涨幅排名", "机构关注度", "行业关注度", "投资评级选股"

[源码](../stock_fundamental/stock_fundamental_recommend.go)

<a id="stockinstituterecommenddetail"></a>

## StockInstituteRecommendDetail

```go
func StockInstituteRecommendDetail(symbol string) ([]map[string]string, error)
```

StockInstituteRecommendDetail 新浪财经-机构推荐池-股票评级记录 symbol: 股票代码

[源码](../stock_fundamental/stock_fundamental_recommend.go)

<a id="stockipodeclareem"></a>

## StockIpoDeclareEm

```go
func StockIpoDeclareEm() ([]StockIpoDeclareEmItem, error)
```

StockIpoDeclareEm 东方财富网-数据中心-新股申购-首发申报企业信息

获取首发申报企业信息，包含企业名称、最新状态、注册地、保荐机构等信息

返回:

  - \[]StockIpoDeclareEmItem: 首发申报企业信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_ipo_em.go)

<a id="stockipoinfo"></a>

## StockIpoInfo

```go
func StockIpoInfo(stock string) ([]StockIpoInfoItem, error)
```

StockIpoInfo 新浪财经-新股发行

获取指定股票的新股发行信息

参数:

  - stock: 股票代码，如 "600004"

返回:

  - \[]StockIpoInfo: 新股发行信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockiporeviewem"></a>

## StockIpoReviewEm

```go
func StockIpoReviewEm() ([]StockIpoReviewEmItem, error)
```

StockIpoReviewEm 东方财富网-数据中心-新股申购-过会企业信息

获取新股上会信息，包含企业名称、股票简称、上市板块、审核状态等信息

返回:

  - \[]StockIpoReviewEmItem: 过会企业信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_ipo_em.go)

<a id="stockipotutorem"></a>

## StockIpoTutorEm

```go
func StockIpoTutorEm() ([]StockIpoTutorEmItem, error)
```

StockIpoTutorEm 东方财富网-数据中心-新股申购-辅导备案信息

获取IPO辅导信息，包含企业名称、辅导机构、辅导状态、报告类型等信息

返回:

  - \[]StockIpoTutorEmItem: 辅导备案信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_ipo_em.go)

<a id="stockkcbsse"></a>

## StockKcbSse

```go
func StockKcbSse() ([]StockKcbSseItem, error)
```

StockKcbSse 上交所科创板-股票发行

获取上交所科创板股票发行信息

返回:

  - \[]StockKcbSseItem: 科创板信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_kcb_sse.go)

<a id="stockmainstockholder"></a>

## StockMainStockHolder

```go
func StockMainStockHolder(stock string) ([]StockMainStockHolderItem, error)
```

StockMainStockHolder 新浪财经-股本股东-主要股东

获取指定股票的主要股东信息

参数:

  - stock: 股票代码，如 "600004"

返回:

  - \[]StockMainStockHolder: 主要股东信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_finance_sina.go)

<a id="stockmanagementchangeths"></a>

## StockManagementChangeThs

```go
func StockManagementChangeThs(symbol string) ([]StockManagementChangeThsItem, error)
```

StockManagementChangeThs 同花顺-公司大事-高管持股变动

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stocknoticereport"></a>

## StockNoticeReport

```go
func StockNoticeReport(symbol, date string) ([]StockNoticeReportItem, error)
```

StockNoticeReport 东方财富网-数据中心-公告大全-沪深京 A 股公告 symbol: 报告类型，可选 "全部", "重大事项", "财务报告", "融资公告", "风险提示", "资产重组", "信息变更", "持股变动" date: 指定日期，格式 "20220511"

[源码](../stock_fundamental/stock_fundamental_notice.go)

<a id="stockprofitforecastem"></a>

## StockProfitForecastEm

```go
func StockProfitForecastEm(symbol string) ([]StockProfitForecastEmItem, error)
```

StockProfitForecastEm 东方财富网-数据中心-研究报告-盈利预测

获取东方财富网的盈利预测数据，包含代码、名称、研报数、机构投资评级、预测每股收益等信息

参数:

  - symbol: 行业板块，默认为空获取全部。可以通过 stock\_board\_industry\_name\_em() 获取行业板块列表

返回:

  - \[]StockProfitForecastEmItem: 盈利预测数据列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_profit_forecast_em.go)

<a id="stockprofitforecastths"></a>

## StockProfitForecastThs

```go
func StockProfitForecastThs(symbol, indicator string) ([]map[string]interface{}, error)
```

StockProfitForecastThs 同花顺-盈利预测

获取同花顺网站的盈利预测数据，支持多种指标类型

参数:

  - symbol: 股票代码，如 "600519"
  - indicator: 指标类型，可选值:
  - "预测年报每股收益"
  - "预测年报净利润"
  - "业绩预测详表-机构"
  - "业绩预测详表-详细指标预测"

返回:

  - \[]map\[string]interface{}: 盈利预测数据（动态列）
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_zyjs_ths.go)

<a id="stockprofitforecastthsdetail"></a>

## StockProfitForecastThsDetail

```go
func StockProfitForecastThsDetail(symbol, indicator string) (interface{}, error)
```

StockProfitForecastThsDetail 同花顺-盈利预测（详细版） symbol: 股票代码 indicator: 指标类型，可选 "预测年报每股收益", "预测年报净利润", "业绩预测详表-机构", "业绩预测详表-详细指标预测"

[源码](../stock_fundamental/stock_fundamental_profit_forecast_ths.go)

<a id="stockregisterallem"></a>

## StockRegisterAllEm

```go
func StockRegisterAllEm() ([]StockRegisterEmItem, error)
```

StockRegisterAllEm 东方财富网-IPO审核信息-全部

获取全部IPO审核信息，包含企业名称、最新状态、注册地、行业、保荐机构等信息

返回:

  - \[]StockRegisterEmItem: IPO审核信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_register_em.go)

<a id="stockregisterbj"></a>

## StockRegisterBj

```go
func StockRegisterBj() ([]StockRegisterEmItem, error)
```

StockRegisterBj 北交所注册制股票

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockregistercyb"></a>

## StockRegisterCyb

```go
func StockRegisterCyb() ([]StockRegisterEmItem, error)
```

StockRegisterCyb 东方财富网-IPO审核信息-创业板

获取创业板IPO审核信息

返回:

  - \[]StockRegisterEmItem: 创业板IPO审核信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_register_em.go)

<a id="stockregisterdb"></a>

## StockRegisterDb

```go
func StockRegisterDb() ([]StockRegisterEmItem, error)
```

StockRegisterDb 主板注册制股票

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockregisterkcb"></a>

## StockRegisterKcb

```go
func StockRegisterKcb() ([]StockRegisterEmItem, error)
```

StockRegisterKcb 东方财富网-IPO审核信息-科创板

获取科创板IPO审核信息

返回:

  - \[]StockRegisterEmItem: 科创板IPO审核信息列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_register_em.go)

<a id="stockregistersh"></a>

## StockRegisterSh

```go
func StockRegisterSh() ([]StockRegisterEmItem, error)
```

StockRegisterSh 上交所注册制股票

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockregistersz"></a>

## StockRegisterSz

```go
func StockRegisterSz() ([]StockRegisterEmItem, error)
```

StockRegisterSz 深交所注册制股票

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockrestrictedreleasedetailem"></a>

## StockRestrictedReleaseDetailEm

```go
func StockRestrictedReleaseDetailEm(startDate, endDate string) ([]StockRestrictedReleaseDetailEmItem, error)
```

StockRestrictedReleaseDetailEm 东方财富网-限售股解禁详情

获取限售股解禁详情数据，包含股票代码、股票简称、解禁时间、限售股类型、解禁数量等信息

参数:

  - startDate: 开始时间，格式: "20221202"
  - endDate: 结束时间，格式: "20241202"

返回:

  - \[]StockRestrictedReleaseDetailEmItem: 限售股解禁详情列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_restricted_em.go)

<a id="stockrestrictedreleasequeueem"></a>

## StockRestrictedReleaseQueueEm

```go
func StockRestrictedReleaseQueueEm(symbol string) ([]StockRestrictedReleaseQueueEmItem, error)
```

StockRestrictedReleaseQueueEm 东方财富网-个股限售解禁批次

获取个股限售解禁批次数据，包含解禁时间、解禁股东数、解禁数量、实际解禁数量市值等信息

参数:

  - symbol: 股票代码，如 "600000"

返回:

  - \[]StockRestrictedReleaseQueueEmItem: 个股限售解禁批次列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_restricted_em.go)

<a id="stockrestrictedreleasestockholderem"></a>

## StockRestrictedReleaseStockholderEm

```go
func StockRestrictedReleaseStockholderEm(symbol string) (dataframe.DataFrame, error)
```

StockRestrictedReleaseStockholderEm 限售股解禁-股东详情

[源码](../stock_fundamental/stock_register_extra_em.go)

<a id="stockrestrictedreleasesummaryem"></a>

## StockRestrictedReleaseSummaryEm

```go
func StockRestrictedReleaseSummaryEm(symbol, startDate, endDate string) ([]StockRestrictedReleaseSummaryEmItem, error)
```

StockRestrictedReleaseSummaryEm 东方财富网-限售股解禁汇总

获取限售股解禁汇总数据，包含解禁时间、当日解禁股票家数、解禁数量、实际解禁市值等信息

参数:

  - symbol: 标的市场，可选值: "全部股票", "沪市A股", "科创板", "深市A股", "创业板", "京市A股"
  - startDate: 开始时间，格式: "20221101"
  - endDate: 结束时间，格式: "20221209"

返回:

  - \[]StockRestrictedReleaseSummaryEmItem: 限售股解禁汇总列表
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_restricted_em.go)

<a id="stockshareholderchangeths"></a>

## StockShareholderChangeThs

```go
func StockShareholderChangeThs(symbol string) ([]StockShareholderChangeThsItem, error)
```

StockShareholderChangeThs 同花顺-公司大事-股东持股变动

[源码](../stock_fundamental/stock_fundamental_finance_ths.go)

<a id="stockzhagbjgem"></a>

## StockZhAGbjgEm

```go
func StockZhAGbjgEm(symbol string) ([]StockZhAGbjgEmItem, error)
```

StockZhAGbjgEm 东方财富-A股数据-股本结构

获取指定股票的股本结构数据

参数:

  - symbol: 带市场标识的股票代码，如 "603392.SH"

返回:

  - \[]StockZhAGbjgEmItem: 股本结构数据
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_gbjg_zygc_em.go)

<a id="stockzygcem"></a>

## StockZygcEm

```go
func StockZygcEm(symbol string) ([]StockZygcEmItem, error)
```

StockZygcEm 东方财富网-个股-主营构成

获取指定股票的主营构成数据

参数:

  - symbol: 带市场标识的股票代码，如 "SH688041"

返回:

  - \[]StockZygcEmItem: 主营构成数据
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_gbjg_zygc_em.go)

<a id="stockzyjsths"></a>

## StockZyjsThs

```go
func StockZyjsThs(symbol string) (map[string]string, error)
```

StockZyjsThs 同花顺-主营介绍

获取同花顺网站的主营介绍数据，包含产品名称、业务类型等信息

参数:

  - symbol: 股票代码，如 "000066"

返回:

  - map\[string]string: 主营介绍数据，键值对形式，如 "产品名称": "业务类型"
  - error: 错误信息

[源码](../stock_fundamental/stock_fundamental_zyjs_ths.go)
