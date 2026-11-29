<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# stock

[API 索引](README.md) · [Go 源码](../stock) · [维护说明](maintenance.md)

## 用法示例

```go
package main

import (
	"fmt"
	"log"

	"github.com/BlakeLiAFK/akshare/stock"
)

func main() {
	bars, err := stock.StockZhAHist("000001", "daily", "20261123", "20261127", "")
	if err != nil {
		log.Fatal(err)
	}
	for _, bar := range bars {
		fmt.Printf("%s  %.2f\n", bar.Date.Format("2006-01-02"), bar.Close)
	}
}
```

## 目录

- [`BuildURL`](#buildurl)
- [`FormatStockCode`](#formatstockcode)
- [`GetPreviousTradingDay`](#getprevioustradingday)
- [`GetStockName`](#getstockname)
- [`IsTradingDay`](#istradingday)
- [`ParseStockCode`](#parsestockcode)
- [`StockAllotmentCninfo`](#stockallotmentcninfo)
- [`StockAskBidEm`](#stockaskbidem)
- [`StockBidAskEm`](#stockbidaskem)
- [`StockBoardConceptConsEm`](#stockboardconceptconsem)
- [`StockBoardConceptHistEm`](#stockboardconcepthistem)
- [`StockBoardConceptHistMinEm`](#stockboardconcepthistminem)
- [`StockBoardConceptNameEm`](#stockboardconceptnameem)
- [`StockBoardConceptSpotEm`](#stockboardconceptspotem)
- [`StockBoardIndustryConsEm`](#stockboardindustryconsem)
- [`StockBoardIndustryHistEm`](#stockboardindustryhistem)
- [`StockBoardIndustryHistMinEm`](#stockboardindustryhistminem)
- [`StockBoardIndustryNameEm`](#stockboardindustrynameem)
- [`StockBoardIndustrySpotEm`](#stockboardindustryspotem)
- [`StockBusinessEm`](#stockbusinessem)
- [`StockCgEquityMortgageCninfo`](#stockcgequitymortgagecninfo)
- [`StockCgEquityMortgageEm`](#stockcgequitymortgageem)
- [`StockCgGuaranteeCninfo`](#stockcgguaranteecninfo)
- [`StockCgGuaranteeEm`](#stockcgguaranteeem)
- [`StockCgLawsuitCninfo`](#stockcglawsuitcninfo)
- [`StockCgLawsuitEm`](#stockcglawsuitem)
- [`StockDividendCninfo`](#stockdividendcninfo)
- [`StockDtPoolEm`](#stockdtpoolem)
- [`StockDzjyGgMx`](#stockdzjyggmx)
- [`StockDzjyHygtj`](#stockdzjyhygtj)
- [`StockDzjyHyyybtj`](#stockdzjyhyyybtj)
- [`StockDzjyMrTj`](#stockdzjymrtj)
- [`StockDzjyMrmx`](#stockdzjymrmx)
- [`StockDzjySctj`](#stockdzjysctj)
- [`StockDzjyYybPm`](#stockdzjyyybpm)
- [`StockFundEm`](#stockfundem)
- [`StockFundFlowEm`](#stockfundflowem)
- [`StockFundHoldEm`](#stockfundholdem)
- [`StockFundHoldRankEm`](#stockfundholdrankem)
- [`StockGsrlEm`](#stockgsrlem)
- [`StockGsrlGsdtEm`](#stockgsrlgsdtem)
- [`StockHkCompanyProfileEm`](#stockhkcompanyprofileem)
- [`StockHkComparisonEm`](#stockhkcomparisonem)
- [`StockHkDailyEm`](#stockhkdailyem)
- [`StockHkDividendPayoutEm`](#stockhkdividendpayoutem)
- [`StockHkFamousEm`](#stockhkfamousem)
- [`StockHkFamousSina`](#stockhkfamoussina)
- [`StockHkFhpxDetailThs`](#stockhkfhpxdetailths)
- [`StockHkFhpxThs`](#stockhkfhpxths)
- [`StockHkFinancialIndicatorEm`](#stockhkfinancialindicatorem)
- [`StockHkGrowthComparisonEm`](#stockhkgrowthcomparisonem)
- [`StockHkHistSina`](#stockhkhistsina)
- [`StockHkHotRankEm`](#stockhkhotrankem)
- [`StockHkMinuteSina`](#stockhkminutesina)
- [`StockHkScaleComparisonEm`](#stockhkscalecomparisonem)
- [`StockHkSecurityProfileEm`](#stockhksecurityprofileem)
- [`StockHkSpotEm`](#stockhkspotem)
- [`StockHkSpotSina`](#stockhkspotsina)
- [`StockHkValuationComparisonEm`](#stockhkvaluationcomparisonem)
- [`StockHoldChangeCninfo`](#stockholdchangecninfo)
- [`StockHoldControlCninfo`](#stockholdcontrolcninfo)
- [`StockHoldControlEm`](#stockholdcontrolem)
- [`StockHoldManagementDetailCninfo`](#stockholdmanagementdetailcninfo)
- [`StockHoldManagementPersonEm`](#stockholdmanagementpersonem)
- [`StockHoldNumCninfo`](#stockholdnumcninfo)
- [`StockHoldNumCninfoDetail`](#stockholdnumcninfodetail)
- [`StockHotKeywordEm`](#stockhotkeywordem)
- [`StockHotRankDetailEm`](#stockhotrankdetailem)
- [`StockHotRankDetailRealtimeEm`](#stockhotrankdetailrealtimeem)
- [`StockHotRankEm`](#stockhotrankem)
- [`StockHotRankLatestEm`](#stockhotranklatestem)
- [`StockHotRankRelateEm`](#stockhotrankrelateem)
- [`StockHotSearchBaidu`](#stockhotsearchbaidu)
- [`StockHotUpEm`](#stockhotupem)
- [`StockHsgtBoardRank`](#stockhsgtboardrank)
- [`StockHsgtHoldStock`](#stockhsgtholdstock)
- [`StockHsgtNorthNetFlowIn`](#stockhsgtnorthnetflowin)
- [`StockIndividualFundFlowEm`](#stockindividualfundflowem)
- [`StockIndividualFundFlowRankEm`](#stockindividualfundflowrankem)
- [`StockIndividualInfoEm`](#stockindividualinfoem)
- [`StockIndustryCategory`](#stockindustrycategory)
- [`StockIndustryCninfo`](#stockindustrycninfo)
- [`StockIndustryConst`](#stockindustryconst)
- [`StockIndustryPe`](#stockindustrype)
- [`StockIndustryPeCninfo`](#stockindustrypecninfo)
- [`StockIndustryPeRatioCninfo`](#stockindustryperatiocninfo)
- [`StockIndustrySw`](#stockindustrysw)
- [`StockIndustrySwConstituent`](#stockindustryswconstituent)
- [`StockIndustrySwDaily`](#stockindustryswdaily)
- [`StockIndustrySwIndex`](#stockindustryswindex)
- [`StockIndustrySwSpot`](#stockindustryswspot)
- [`StockInfoACodeNameEm`](#stockinfoacodenameem)
- [`StockInfoBjNameCode`](#stockinfobjnamecode)
- [`StockInfoChangeName`](#stockinfochangename)
- [`StockInfoEm`](#stockinfoem)
- [`StockInfoEmList`](#stockinfoemlist)
- [`StockInfoShDelist`](#stockinfoshdelist)
- [`StockInfoShNameCode`](#stockinfoshnamecode)
- [`StockInfoSzChangeName`](#stockinfoszchangename)
- [`StockInfoSzDelist`](#stockinfoszdelist)
- [`StockInfoSzNameCode`](#stockinfosznamecode)
- [`StockIntradayEm`](#stockintradayem)
- [`StockIntradaySina`](#stockintradaysina)
- [`StockIpoSummaryCninfo`](#stockiposummarycninfo)
- [`StockJsWeiboNlpTime`](#stockjsweibonlptime)
- [`StockJsWeiboReport`](#stockjsweiboreport)
- [`StockKcbReport`](#stockkcbreport)
- [`StockMainFundFlow`](#stockmainfundflow)
- [`StockMarketActivity`](#stockmarketactivity)
- [`StockMarketFundFlow`](#stockmarketfundflow)
- [`StockMarketFundFlowEm`](#stockmarketfundflowem)
- [`StockMarketSummary`](#stockmarketsummary)
- [`StockNewCninfo`](#stocknewcninfo)
- [`StockNewGhCninfo`](#stocknewghcninfo)
- [`StockNewIpoCninfo`](#stocknewipocninfo)
- [`StockNewsCx`](#stocknewscx)
- [`StockNewsEm`](#stocknewsem)
- [`StockProfileCninfo`](#stockprofilecninfo)
- [`StockProfileDetailEm`](#stockprofiledetailem)
- [`StockProfileEm`](#stockprofileem)
- [`StockQsJyEm`](#stockqsjyem)
- [`StockRankForecast`](#stockrankforecast)
- [`StockRankForecastCninfo`](#stockrankforecastcninfo)
- [`StockRepurchaseEm`](#stockrepurchaseem)
- [`StockSectorCodeNameEm`](#stocksectorcodenameem)
- [`StockShareChangeCninfo`](#stocksharechangecninfo)
- [`StockShareChangesEm`](#stocksharechangesem)
- [`StockShareHoldEm`](#stockshareholdem)
- [`StockSseSummary`](#stockssesummary)
- [`StockStopEm`](#stockstopem)
- [`StockSzseSummary`](#stockszsesummary)
- [`StockUsDailyEm`](#stockusdailyem)
- [`StockUsFamousEm`](#stockusfamousem)
- [`StockUsFamousSina`](#stockusfamoussina)
- [`StockUsHistSina`](#stockushistsina)
- [`StockUsJs`](#stockusjs)
- [`StockUsJsSina`](#stockusjssina)
- [`StockUsPink`](#stockuspink)
- [`StockUsPinkSina`](#stockuspinksina)
- [`StockUsSpotEm`](#stockusspotem)
- [`StockUsSpotSina`](#stockusspotsina)
- [`StockWeiboNlp`](#stockweibonlp)
- [`StockXqComments`](#stockxqcomments)
- [`StockXqHot`](#stockxqhot)
- [`StockZbPoolEm`](#stockzbpoolem)
- [`StockZhAHist`](#stockzhahist)
- [`StockZhAHistSina`](#stockzhahistsina)
- [`StockZhAMinuteSina`](#stockzhaminutesina)
- [`StockZhASpotEm`](#stockzhaspotem)
- [`StockZhASpotSina`](#stockzhaspotsina)
- [`StockZhATickSina`](#stockzhaticksina)
- [`StockZhATickTx`](#stockzhaticktx)
- [`StockZhAhDaily`](#stockzhahdaily)
- [`StockZhAhName`](#stockzhahname)
- [`StockZhAhSpot`](#stockzhahspot)
- [`StockZhAhTx`](#stockzhahtx)
- [`StockZhBHistSina`](#stockzhbhistsina)
- [`StockZhBSpotSina`](#stockzhbspotsina)
- [`StockZhComparisonEm`](#stockzhcomparisonem)
- [`StockZhDupontComparisonEm`](#stockzhdupontcomparisonem)
- [`StockZhGrowthComparisonEm`](#stockzhgrowthcomparisonem)
- [`StockZhKcbHistSina`](#stockzhkcbhistsina)
- [`StockZhKcbSpotSina`](#stockzhkcbspotsina)
- [`StockZhScaleComparisonEm`](#stockzhscalecomparisonem)
- [`StockZhValuationComparisonEm`](#stockzhvaluationcomparisonem)
- [`StockZtPoolEm`](#stockztpoolem)
- [`ValidateStockCode`](#validatestockcode)

<a id="buildurl"></a>

## BuildURL

```go
func BuildURL(baseURL string, params map[string]string) string
```

BuildURL 构建完整URL

[源码](../stock/cons.go)

<a id="formatstockcode"></a>

## FormatStockCode

```go
func FormatStockCode(symbol, market string) string
```

FormatStockCode 格式化股票代码

[源码](../stock/cons.go)

<a id="getprevioustradingday"></a>

## GetPreviousTradingDay

```go
func GetPreviousTradingDay(date string) string
```

GetPreviousTradingDay 获取前一个交易日

[源码](../stock/cons.go)

<a id="getstockname"></a>

## GetStockName

```go
func GetStockName(symbol, market string) string
```

GetStockName 获取股票名称（简化实现）

[源码](../stock/cons.go)

<a id="istradingday"></a>

## IsTradingDay

```go
func IsTradingDay(date string) bool
```

IsTradingDay 判断是否为交易日

[源码](../stock/cons.go)

<a id="parsestockcode"></a>

## ParseStockCode

```go
func ParseStockCode(code string) (symbol, market string)
```

ParseStockCode 解析股票代码

[源码](../stock/cons.go)

<a id="stockallotmentcninfo"></a>

## StockAllotmentCninfo

```go
func StockAllotmentCninfo() (dataframe.DataFrame, error)
```

StockAllotmentCninfo 巨潮资讯-配股

[源码](../stock/stock_ipo_dividend.go)

<a id="stockaskbidem"></a>

## StockAskBidEm

```go
func StockAskBidEm(symbol string) (dataframe.DataFrame, error)
```

StockAskBidEm 东方财富-买卖盘数据

[源码](../stock/stock_intraday.go)

<a id="stockbidaskem"></a>

## StockBidAskEm

```go
func StockBidAskEm(symbol string) (dataframe.DataFrame, error)
```

StockBidAskEm 东方财富-行情报价 symbol: 股票代码

[源码](../stock/stock_ask_bid_em.go)

<a id="stockboardconceptconsem"></a>

## StockBoardConceptConsEm

```go
func StockBoardConceptConsEm(boardCode string) ([]BoardStock, error)
```

StockBoardConceptConsEm 获取概念板块成分股（东方财富数据源）

参数:

  - boardCode: 板块代码，如 "BK0493"

返回:

  - \[]BoardStock: 成分股列表
  - error: 错误信息

[源码](../stock/stock_board_concept_em.go)

<a id="stockboardconcepthistem"></a>

## StockBoardConceptHistEm

```go
func StockBoardConceptHistEm(symbol, period, startDate, endDate, adjust string) (dataframe.DataFrame, error)
```

StockBoardConceptHistEm 东方财富-概念板块-历史行情 symbol: 板块代码，如 BK0493 period: 周期，daily/weekly/monthly startDate: 开始日期，如 20240101 endDate: 结束日期，如 20240115 adjust: 复权类型，qfq/hfq/空

[源码](../stock/stock_board_hist_em.go)

<a id="stockboardconcepthistminem"></a>

## StockBoardConceptHistMinEm

```go
func StockBoardConceptHistMinEm(symbol, period string) (dataframe.DataFrame, error)
```

StockBoardConceptHistMinEm 东方财富-概念板块-分钟行情 symbol: 板块代码 period: 周期，1/5/15/30/60分钟

[源码](../stock/stock_board_hist_em.go)

<a id="stockboardconceptnameem"></a>

## StockBoardConceptNameEm

```go
func StockBoardConceptNameEm() ([]BoardInfo, error)
```

StockBoardConceptNameEm 获取概念板块名称列表（东方财富数据源）

返回:

  - \[]BoardInfo: 概念板块列表
  - error: 错误信息

[源码](../stock/stock_board_concept_em.go)

<a id="stockboardconceptspotem"></a>

## StockBoardConceptSpotEm

```go
func StockBoardConceptSpotEm() ([]BoardInfo, error)
```

StockBoardConceptSpotEm 获取概念板块实时行情（东方财富数据源）

返回:

  - \[]BoardInfo: 概念板块实时行情列表
  - error: 错误信息

说明: 与 StockBoardConceptNameEm 返回相同数据

[源码](../stock/stock_board_concept_em.go)

<a id="stockboardindustryconsem"></a>

## StockBoardIndustryConsEm

```go
func StockBoardIndustryConsEm(boardCode string) ([]BoardStock, error)
```

StockBoardIndustryConsEm 获取行业板块成分股（东方财富数据源）

参数:

  - boardCode: 板块代码，如 "BK0475"

返回:

  - \[]BoardStock: 成分股列表
  - error: 错误信息

[源码](../stock/stock_board_industry_em.go)

<a id="stockboardindustryhistem"></a>

## StockBoardIndustryHistEm

```go
func StockBoardIndustryHistEm(symbol, period, startDate, endDate, adjust string) (dataframe.DataFrame, error)
```

StockBoardIndustryHistEm 东方财富-行业板块-历史行情

[源码](../stock/stock_board_hist_em.go)

<a id="stockboardindustryhistminem"></a>

## StockBoardIndustryHistMinEm

```go
func StockBoardIndustryHistMinEm(symbol, period string) (dataframe.DataFrame, error)
```

StockBoardIndustryHistMinEm 东方财富-行业板块-分钟行情

[源码](../stock/stock_board_hist_em.go)

<a id="stockboardindustrynameem"></a>

## StockBoardIndustryNameEm

```go
func StockBoardIndustryNameEm() ([]BoardInfo, error)
```

StockBoardIndustryNameEm 获取行业板块名称列表（东方财富数据源）

返回:

  - \[]BoardInfo: 行业板块列表
  - error: 错误信息

[源码](../stock/stock_board_industry_em.go)

<a id="stockboardindustryspotem"></a>

## StockBoardIndustrySpotEm

```go
func StockBoardIndustrySpotEm() ([]BoardInfo, error)
```

StockBoardIndustrySpotEm 获取行业板块实时行情（东方财富数据源）

返回:

  - \[]BoardInfo: 行业板块实时行情列表
  - error: 错误信息

说明: 与 StockBoardIndustryNameEm 返回相同数据

[源码](../stock/stock_board_industry_em.go)

<a id="stockbusinessem"></a>

## StockBusinessEm

```go
func StockBusinessEm(symbol string) (dataframe.DataFrame, error)
```

StockBusinessEm 东方财富-主营业务

[源码](../stock/stock_profile_em.go)

<a id="stockcgequitymortgagecninfo"></a>

## StockCgEquityMortgageCninfo

```go
func StockCgEquityMortgageCninfo(date string) (dataframe.DataFrame, error)
```

StockCgEquityMortgageCninfo 巨潮资讯-数据中心-专题统计-公司治理-股权质押 date: 统计日期 YYYYMMDD

[源码](../stock/stock_cg_equity_mortgage.go)

<a id="stockcgequitymortgageem"></a>

## StockCgEquityMortgageEm

```go
func StockCgEquityMortgageEm(symbol string) (dataframe.DataFrame, error)
```

StockCgEquityMortgageEm 东方财富-股权质押

[源码](../stock/stock_cg_em.go)

<a id="stockcgguaranteecninfo"></a>

## StockCgGuaranteeCninfo

```go
func StockCgGuaranteeCninfo(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockCgGuaranteeCninfo 巨潮资讯-数据中心-专题统计-公司治理-对外担保 symbol: 市场 "全部", "深市主板", "沪市", "创业板", "科创板" startDate: 开始日期 YYYYMMDD endDate: 结束日期 YYYYMMDD

[源码](../stock/stock_cg_guarantee.go)

<a id="stockcgguaranteeem"></a>

## StockCgGuaranteeEm

```go
func StockCgGuaranteeEm(symbol string) (dataframe.DataFrame, error)
```

StockCgGuaranteeEm 东方财富-对外担保

[源码](../stock/stock_cg_em.go)

<a id="stockcglawsuitcninfo"></a>

## StockCgLawsuitCninfo

```go
func StockCgLawsuitCninfo(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockCgLawsuitCninfo 巨潮资讯-数据中心-专题统计-公司治理-公司诉讼 symbol: 市场 "全部", "深市主板", "沪市", "创业板", "科创板" startDate: 开始日期 YYYYMMDD endDate: 结束日期 YYYYMMDD

[源码](../stock/stock_cg_lawsuit.go)

<a id="stockcglawsuitem"></a>

## StockCgLawsuitEm

```go
func StockCgLawsuitEm(symbol string) (dataframe.DataFrame, error)
```

StockCgLawsuitEm 东方财富-法律诉讼

[源码](../stock/stock_cg_em.go)

<a id="stockdividendcninfo"></a>

## StockDividendCninfo

```go
func StockDividendCninfo(symbol string) (dataframe.DataFrame, error)
```

StockDividendCninfo 巨潮资讯-分红配送

[源码](../stock/stock_ipo_dividend.go)

<a id="stockdtpoolem"></a>

## StockDtPoolEm

```go
func StockDtPoolEm(date string) (dataframe.DataFrame, error)
```

StockDtPoolEm 东方财富-跌停板池

[源码](../stock/stock_zh_a_special.go)

<a id="stockdzjyggmx"></a>

## StockDzjyGgMx

```go
func StockDzjyGgMx(symbol string) (dataframe.DataFrame, error)
```

StockDzjyGgMx 东方财富-大宗交易-个股明细

[源码](../stock/stock_dzjy_em.go)

<a id="stockdzjyhygtj"></a>

## StockDzjyHygtj

```go
func StockDzjyHygtj() (dataframe.DataFrame, error)
```

StockDzjyHygtj 东方财富-大宗交易-活跃股统计

[源码](../stock/stock_dzjy_full_em.go)

<a id="stockdzjyhyyybtj"></a>

## StockDzjyHyyybtj

```go
func StockDzjyHyyybtj() (dataframe.DataFrame, error)
```

StockDzjyHyyybtj 东方财富-大宗交易-活跃营业部统计

[源码](../stock/stock_dzjy_full_em.go)

<a id="stockdzjymrtj"></a>

## StockDzjyMrTj

```go
func StockDzjyMrTj(startDate, endDate string) (dataframe.DataFrame, error)
```

StockDzjyMrTj 东方财富-大宗交易-每日统计

[源码](../stock/stock_dzjy_em.go)

<a id="stockdzjymrmx"></a>

## StockDzjyMrmx

```go
func StockDzjyMrmx(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockDzjyMrmx 东方财富-大宗交易-每日明细 symbol: A股/B股/基金/债券 startDate: 开始日期 endDate: 结束日期

[源码](../stock/stock_dzjy_full_em.go)

<a id="stockdzjysctj"></a>

## StockDzjySctj

```go
func StockDzjySctj() (dataframe.DataFrame, error)
```

StockDzjySctj 东方财富-大宗交易-市场统计

[源码](../stock/stock_dzjy_full_em.go)

<a id="stockdzjyyybpm"></a>

## StockDzjyYybPm

```go
func StockDzjyYybPm(symbol string) (dataframe.DataFrame, error)
```

StockDzjyYybPm 东方财富-大宗交易-营业部排名

[源码](../stock/stock_dzjy_em.go)

<a id="stockfundem"></a>

## StockFundEm

```go
func StockFundEm(symbol string) (dataframe.DataFrame, error)
```

StockFundEm 东方财富-股票资金流向

[源码](../stock/stock_fund_em.go)

<a id="stockfundflowem"></a>

## StockFundFlowEm

```go
func StockFundFlowEm(sector string) (dataframe.DataFrame, error)
```

StockFundFlowEm 东方财富-板块资金流向

[源码](../stock/stock_fund_em.go)

<a id="stockfundholdem"></a>

## StockFundHoldEm

```go
func StockFundHoldEm(symbol, date string) (dataframe.DataFrame, error)
```

StockFundHoldEm 东方财富-基金持股

[源码](../stock/stock_fund_hold.go)

<a id="stockfundholdrankem"></a>

## StockFundHoldRankEm

```go
func StockFundHoldRankEm(date string) (dataframe.DataFrame, error)
```

StockFundHoldRankEm 东方财富-基金持股排名

[源码](../stock/stock_fund_hold.go)

<a id="stockgsrlem"></a>

## StockGsrlEm

```go
func StockGsrlEm() (dataframe.DataFrame, error)
```

StockGsrlEm 东方财富-高送转

[源码](../stock/stock_cg_em.go)

<a id="stockgsrlgsdtem"></a>

## StockGsrlGsdtEm

```go
func StockGsrlGsdtEm(date string) (dataframe.DataFrame, error)
```

StockGsrlGsdtEm 东方财富网-数据中心-股市日历-公司动态 date: 交易日 YYYYMMDD

[源码](../stock/stock_gsrl_em.go)

<a id="stockhkcompanyprofileem"></a>

## StockHkCompanyProfileEm

```go
func StockHkCompanyProfileEm(symbol string) (dataframe.DataFrame, error)
```

StockHkCompanyProfileEm 东方财富-港股-公司概况

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhkcomparisonem"></a>

## StockHkComparisonEm

```go
func StockHkComparisonEm(symbols string) (dataframe.DataFrame, error)
```

StockHkComparisonEm 东方财富-港股对比

[源码](../stock/stock_comparison.go)

<a id="stockhkdailyem"></a>

## StockHkDailyEm

```go
func StockHkDailyEm(code, startDate, endDate, adjust string) ([]StockKLine, error)
```

StockHkDailyEm 获取港股历史K线（东方财富数据源）

参数:

  - code: 港股代码，如 "00700"
  - startDate: 开始日期，格式 "20240101"
  - endDate: 结束日期，格式 "20240131"
  - adjust: 复权类型，"qfq"(前复权), "hfq"(后复权), ""(不复权)

返回:

  - \[]StockKLine: K线数据列表
  - error: 错误信息

[源码](../stock/stock_hk.go)

<a id="stockhkdividendpayoutem"></a>

## StockHkDividendPayoutEm

```go
func StockHkDividendPayoutEm(symbol string) (dataframe.DataFrame, error)
```

StockHkDividendPayoutEm 东方财富-港股-派息记录

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhkfamousem"></a>

## StockHkFamousEm

```go
func StockHkFamousEm() (dataframe.DataFrame, error)
```

StockHkFamousEm 东方财富-港股知名股票

[源码](../stock/stock_hk_famous.go)

<a id="stockhkfamoussina"></a>

## StockHkFamousSina

```go
func StockHkFamousSina(symbol string) (dataframe.DataFrame, error)
```

StockHkFamousSina 新浪港股知名股票

[源码](../stock/stock_hk_sina.go)

<a id="stockhkfhpxdetailths"></a>

## StockHkFhpxDetailThs

```go
func StockHkFhpxDetailThs(symbol string) (dataframe.DataFrame, error)
```

StockHkFhpxDetailThs 同花顺-港股-分红派息详情 symbol: 股票代码

[源码](../stock/stock_hk_fhpx_ths.go)

<a id="stockhkfhpxths"></a>

## StockHkFhpxThs

```go
func StockHkFhpxThs() (dataframe.DataFrame, error)
```

StockHkFhpxThs 同花顺-港股分红派息

[源码](../stock/stock_stop.go)

<a id="stockhkfinancialindicatorem"></a>

## StockHkFinancialIndicatorEm

```go
func StockHkFinancialIndicatorEm(symbol string) (dataframe.DataFrame, error)
```

StockHkFinancialIndicatorEm 东方财富-港股-财务指标

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhkgrowthcomparisonem"></a>

## StockHkGrowthComparisonEm

```go
func StockHkGrowthComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockHkGrowthComparisonEm 东方财富-港股-成长能力对比

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhkhistsina"></a>

## StockHkHistSina

```go
func StockHkHistSina(symbol, period, adjust string) (dataframe.DataFrame, error)
```

StockHkHistSina 新浪港股历史数据

[源码](../stock/stock_hk_sina.go)

<a id="stockhkhotrankem"></a>

## StockHkHotRankEm

```go
func StockHkHotRankEm() (dataframe.DataFrame, error)
```

StockHkHotRankEm 东方财富-港股热门排名

[源码](../stock/stock_stop.go)

<a id="stockhkminutesina"></a>

## StockHkMinuteSina

```go
func StockHkMinuteSina(symbol string) (dataframe.DataFrame, error)
```

StockHkMinuteSina 新浪港股分时数据

[源码](../stock/stock_hk_sina.go)

<a id="stockhkscalecomparisonem"></a>

## StockHkScaleComparisonEm

```go
func StockHkScaleComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockHkScaleComparisonEm 东方财富-港股-规模对比

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhksecurityprofileem"></a>

## StockHkSecurityProfileEm

```go
func StockHkSecurityProfileEm(symbol string) (dataframe.DataFrame, error)
```

StockHkSecurityProfileEm 东方财富-港股-证券资料

[源码](../stock/stock_hk_profile_em.go)

<a id="stockhkspotem"></a>

## StockHkSpotEm

```go
func StockHkSpotEm() ([]HKStockQuote, error)
```

StockHkSpotEm 获取港股实时行情（东方财富数据源）

返回:

  - \[]HKStockQuote: 港股行情列表
  - error: 错误信息

[源码](../stock/stock_hk.go)

<a id="stockhkspotsina"></a>

## StockHkSpotSina

```go
func StockHkSpotSina() (dataframe.DataFrame, error)
```

StockHkSpotSina 新浪港股实时行情

[源码](../stock/stock_hk_sina.go)

<a id="stockhkvaluationcomparisonem"></a>

## StockHkValuationComparisonEm

```go
func StockHkValuationComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockHkValuationComparisonEm 东方财富-港股-估值对比

[源码](../stock/stock_hk_profile_em.go)

<a id="stockholdchangecninfo"></a>

## StockHoldChangeCninfo

```go
func StockHoldChangeCninfo(symbol string) (dataframe.DataFrame, error)
```

StockHoldChangeCninfo 巨潮资讯-持股变动

[源码](../stock/stock_hold_change_em.go)

<a id="stockholdcontrolcninfo"></a>

## StockHoldControlCninfo

```go
func StockHoldControlCninfo(symbol string) (dataframe.DataFrame, error)
```

StockHoldControlCninfo 巨潮资讯-实际控制人

[源码](../stock/stock_hold_control_cninfo.go)

<a id="stockholdcontrolem"></a>

## StockHoldControlEm

```go
func StockHoldControlEm(symbol string) (dataframe.DataFrame, error)
```

StockHoldControlEm 东方财富-实际控制人

[源码](../stock/stock_share_hold.go)

<a id="stockholdmanagementdetailcninfo"></a>

## StockHoldManagementDetailCninfo

```go
func StockHoldManagementDetailCninfo(symbol string) (dataframe.DataFrame, error)
```

StockHoldManagementDetailCninfo 巨潮资讯-高管持股明细

[源码](../stock/stock_hold_change_em.go)

<a id="stockholdmanagementpersonem"></a>

## StockHoldManagementPersonEm

```go
func StockHoldManagementPersonEm(symbol string) (dataframe.DataFrame, error)
```

StockHoldManagementPersonEm 东方财富-高管人员持股

[源码](../stock/stock_hold_change_em.go)

<a id="stockholdnumcninfo"></a>

## StockHoldNumCninfo

```go
func StockHoldNumCninfo(symbol string) (dataframe.DataFrame, error)
```

StockHoldNumCninfo 巨潮资讯-股东人数

[源码](../stock/stock_share_hold.go)

<a id="stockholdnumcninfodetail"></a>

## StockHoldNumCninfoDetail

```go
func StockHoldNumCninfoDetail(symbol string) (dataframe.DataFrame, error)
```

StockHoldNumCninfoDetail 巨潮资讯-股东人数详细

[源码](../stock/stock_hold_control_cninfo.go)

<a id="stockhotkeywordem"></a>

## StockHotKeywordEm

```go
func StockHotKeywordEm(symbol string) (dataframe.DataFrame, error)
```

StockHotKeywordEm 东方财富-热门关键词

[源码](../stock/stock_hold_change_em.go)

<a id="stockhotrankdetailem"></a>

## StockHotRankDetailEm

```go
func StockHotRankDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockHotRankDetailEm 东方财富-热度排名详情

[源码](../stock/stock_hold_change_em.go)

<a id="stockhotrankdetailrealtimeem"></a>

## StockHotRankDetailRealtimeEm

```go
func StockHotRankDetailRealtimeEm(symbol string) (dataframe.DataFrame, error)
```

StockHotRankDetailRealtimeEm 东方财富-热度排名实时详情

[源码](../stock/stock_hold_change_em.go)

<a id="stockhotrankem"></a>

## StockHotRankEm

```go
func StockHotRankEm(symbol string) (dataframe.DataFrame, error)
```

StockHotRankEm 东方财富-热门排名

[源码](../stock/stock_hot_rank_em.go)

<a id="stockhotranklatestem"></a>

## StockHotRankLatestEm

```go
func StockHotRankLatestEm(symbol string) (dataframe.DataFrame, error)
```

StockHotRankLatestEm 东方财富-最新热度排名

[源码](../stock/stock_hold_change_em.go)

<a id="stockhotrankrelateem"></a>

## StockHotRankRelateEm

```go
func StockHotRankRelateEm(symbol string) (dataframe.DataFrame, error)
```

StockHotRankRelateEm 东方财富-相关热度排名

[源码](../stock/stock_hold_change_em.go)

<a id="stockhotsearchbaidu"></a>

## StockHotSearchBaidu

```go
func StockHotSearchBaidu() (dataframe.DataFrame, error)
```

StockHotSearchBaidu 百度股市通热搜

[源码](../stock/stock_hot_rank_em.go)

<a id="stockhotupem"></a>

## StockHotUpEm

```go
func StockHotUpEm() (dataframe.DataFrame, error)
```

StockHotUpEm 东方财富-飙升榜

[源码](../stock/stock_hot_rank_em.go)

<a id="stockhsgtboardrank"></a>

## StockHsgtBoardRank

```go
func StockHsgtBoardRank() (dataframe.DataFrame, error)
```

StockHsgtBoardRank 沪深港通板块排行

[源码](../stock/stock_hsgt_em.go)

<a id="stockhsgtholdstock"></a>

## StockHsgtHoldStock

```go
func StockHsgtHoldStock(market, indicator string) (dataframe.DataFrame, error)
```

StockHsgtHoldStock 沪深港通持股

[源码](../stock/stock_hsgt_em.go)

<a id="stockhsgtnorthnetflowin"></a>

## StockHsgtNorthNetFlowIn

```go
func StockHsgtNorthNetFlowIn() (dataframe.DataFrame, error)
```

StockHsgtNorthNetFlowIn 沪股通/深股通资金流向-北向资金净流入

[源码](../stock/stock_hsgt_em.go)

<a id="stockindividualfundflowem"></a>

## StockIndividualFundFlowEm

```go
func StockIndividualFundFlowEm(code string) ([]FundFlow, error)
```

StockIndividualFundFlowEm 获取个股资金流向（东方财富数据源）

参数:

  - code: 股票代码，如 "000001"

返回:

  - \[]FundFlow: 资金流向列表
  - error: 错误信息

[源码](../stock/stock_fund_flow_em.go)

<a id="stockindividualfundflowrankem"></a>

## StockIndividualFundFlowRankEm

```go
func StockIndividualFundFlowRankEm(indicator string) ([]FundFlow, error)
```

StockIndividualFundFlowRankEm 获取资金流向排行（东方财富数据源）

参数:

  - indicator: 排行类型，"今日"/"3日"/"5日"/"10日"

返回:

  - \[]FundFlow: 资金流向排行列表
  - error: 错误信息

[源码](../stock/stock_fund_flow_em.go)

<a id="stockindividualinfoem"></a>

## StockIndividualInfoEm

```go
func StockIndividualInfoEm(code string) (*StockInfo, error)
```

StockIndividualInfoEm 获取个股详细信息（东方财富数据源）

参数:

  - code: 股票代码，如 "000001"

返回:

  - \*StockInfo: 股票详细信息
  - error: 错误信息

[源码](../stock/stock_info.go)

<a id="stockindustrycategory"></a>

## StockIndustryCategory

```go
func StockIndustryCategory(symbol string) (dataframe.DataFrame, error)
```

StockIndustryCategory 行业分类

[源码](../stock/stock_industry.go)

<a id="stockindustrycninfo"></a>

## StockIndustryCninfo

```go
func StockIndustryCninfo(symbol string) (dataframe.DataFrame, error)
```

StockIndustryCninfo 巨潮资讯-行业分类

[源码](../stock/stock_industry_cninfo.go)

<a id="stockindustryconst"></a>

## StockIndustryConst

```go
func StockIndustryConst(symbol string) (dataframe.DataFrame, error)
```

StockIndustryConst 行业成分股

[源码](../stock/stock_industry.go)

<a id="stockindustrype"></a>

## StockIndustryPe

```go
func StockIndustryPe(symbol string) (dataframe.DataFrame, error)
```

StockIndustryPe 行业市盈率

[源码](../stock/stock_industry.go)

<a id="stockindustrypecninfo"></a>

## StockIndustryPeCninfo

```go
func StockIndustryPeCninfo(date string) (dataframe.DataFrame, error)
```

StockIndustryPeCninfo 巨潮资讯-行业市盈率

[源码](../stock/stock_industry_cninfo.go)

<a id="stockindustryperatiocninfo"></a>

## StockIndustryPeRatioCninfo

```go
func StockIndustryPeRatioCninfo(symbol, date string) (dataframe.DataFrame, error)
```

StockIndustryPeRatioCninfo 巨潮资讯-数据中心-行业市盈率 symbol: 行业分类 "证监会行业分类", "国证行业分类" date: 报告期 YYYYMMDD

[源码](../stock/stock_industry_pe_cninfo.go)

<a id="stockindustrysw"></a>

## StockIndustrySw

```go
func StockIndustrySw() (dataframe.DataFrame, error)
```

StockIndustrySw 申万行业分类

[源码](../stock/stock_industry_cninfo.go)

<a id="stockindustryswconstituent"></a>

## StockIndustrySwConstituent

```go
func StockIndustrySwConstituent(symbol string) (dataframe.DataFrame, error)
```

StockIndustrySwConstituent 申万行业成分股 symbol: 行业代码

[源码](../stock/stock_industry_sw.go)

<a id="stockindustryswdaily"></a>

## StockIndustrySwDaily

```go
func StockIndustrySwDaily(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockIndustrySwDaily 申万行业日行情 symbol: 行业代码 startDate: 开始日期 YYYYMMDD endDate: 结束日期 YYYYMMDD

[源码](../stock/stock_industry_sw.go)

<a id="stockindustryswindex"></a>

## StockIndustrySwIndex

```go
func StockIndustrySwIndex() (dataframe.DataFrame, error)
```

StockIndustrySwIndex 申万行业指数列表

[源码](../stock/stock_industry_sw.go)

<a id="stockindustryswspot"></a>

## StockIndustrySwSpot

```go
func StockIndustrySwSpot() (dataframe.DataFrame, error)
```

StockIndustrySwSpot 申万行业实时行情

[源码](../stock/stock_industry_sw.go)

<a id="stockinfoacodenameem"></a>

## StockInfoACodeNameEm

```go
func StockInfoACodeNameEm() ([]StockCodeName, error)
```

StockInfoACodeNameEm 获取 A 股代码名称列表（东方财富数据源）

返回:

  - \[]StockCodeName: 股票代码名称列表
  - error: 错误信息

[源码](../stock/stock_info.go)

<a id="stockinfobjnamecode"></a>

## StockInfoBjNameCode

```go
func StockInfoBjNameCode() (dataframe.DataFrame, error)
```

StockInfoBjNameCode 北交所股票代码

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfochangename"></a>

## StockInfoChangeName

```go
func StockInfoChangeName(symbol string) (dataframe.DataFrame, error)
```

StockInfoChangeName 股票更名历史

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfoem"></a>

## StockInfoEm

```go
func StockInfoEm(symbol string) (dataframe.DataFrame, error)
```

StockInfoEm 东方财富-股票信息

[源码](../stock/stock_info_em.go)

<a id="stockinfoemlist"></a>

## StockInfoEmList

```go
func StockInfoEmList(market string) (dataframe.DataFrame, error)
```

StockInfoEmList 东方财富-股票列表

[源码](../stock/stock_info_em.go)

<a id="stockinfoshdelist"></a>

## StockInfoShDelist

```go
func StockInfoShDelist() (dataframe.DataFrame, error)
```

StockInfoShDelist 上交所退市股票

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfoshnamecode"></a>

## StockInfoShNameCode

```go
func StockInfoShNameCode(symbol string) (dataframe.DataFrame, error)
```

StockInfoShNameCode 上交所股票代码

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfoszchangename"></a>

## StockInfoSzChangeName

```go
func StockInfoSzChangeName(symbol string) (dataframe.DataFrame, error)
```

StockInfoSzChangeName 深交所更名历史

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfoszdelist"></a>

## StockInfoSzDelist

```go
func StockInfoSzDelist() (dataframe.DataFrame, error)
```

StockInfoSzDelist 深交所退市股票

[源码](../stock/stock_info_extra_em.go)

<a id="stockinfosznamecode"></a>

## StockInfoSzNameCode

```go
func StockInfoSzNameCode(symbol string) (dataframe.DataFrame, error)
```

StockInfoSzNameCode 深交所股票代码

[源码](../stock/stock_info_extra_em.go)

<a id="stockintradayem"></a>

## StockIntradayEm

```go
func StockIntradayEm(code string) ([]IntradayQuote, error)
```

StockIntradayEm 获取个股日内分时数据（东方财富数据源）

参数:

  - code: 股票代码，如 "000001"

返回:

  - \[]IntradayQuote: 分时数据列表
  - error: 错误信息

[源码](../stock/stock_zh_a_spot_em.go)

<a id="stockintradaysina"></a>

## StockIntradaySina

```go
func StockIntradaySina(symbol string) (dataframe.DataFrame, error)
```

StockIntradaySina 新浪-分时数据

[源码](../stock/stock_intraday.go)

<a id="stockiposummarycninfo"></a>

## StockIpoSummaryCninfo

```go
func StockIpoSummaryCninfo() (dataframe.DataFrame, error)
```

StockIpoSummaryCninfo 巨潮资讯-IPO汇总

[源码](../stock/stock_ipo_dividend.go)

<a id="stockjsweibonlptime"></a>

## StockJsWeiboNlpTime

```go
func StockJsWeiboNlpTime() (map[string]interface{}, error)
```

StockJsWeiboNlpTime 微博舆情时间数据

[源码](../stock/stock_weibo_nlp.go)

<a id="stockjsweiboreport"></a>

## StockJsWeiboReport

```go
func StockJsWeiboReport(timePeriod string) (dataframe.DataFrame, error)
```

StockJsWeiboReport 微博舆情报告 timePeriod: 时间周期 "CNHOUR12", "CNDAY", "CNWEEK", "CNMONTH"

[源码](../stock/stock_weibo_nlp.go)

<a id="stockkcbreport"></a>

## StockKcbReport

```go
func StockKcbReport(symbol string) (dataframe.DataFrame, error)
```

StockKcbReport 科创板研报

[源码](../stock/stock_comparison.go)

<a id="stockmainfundflow"></a>

## StockMainFundFlow

```go
func StockMainFundFlow() (dataframe.DataFrame, error)
```

StockMainFundFlow 主力资金流向

[源码](../stock/stock_info_extra_em.go)

<a id="stockmarketactivity"></a>

## StockMarketActivity

```go
func StockMarketActivity() (dataframe.DataFrame, error)
```

StockMarketActivity 市场活跃度统计

[源码](../stock/stock_summary.go)

<a id="stockmarketfundflow"></a>

## StockMarketFundFlow

```go
func StockMarketFundFlow() (dataframe.DataFrame, error)
```

StockMarketFundFlow 市场资金流向

[源码](../stock/stock_info_extra_em.go)

<a id="stockmarketfundflowem"></a>

## StockMarketFundFlowEm

```go
func StockMarketFundFlowEm() ([]MarketFundFlow, error)
```

StockMarketFundFlowEm 获取大盘资金流向（东方财富数据源）

返回:

  - \[]MarketFundFlow: 大盘资金流向列表
  - error: 错误信息

[源码](../stock/stock_fund_flow_em.go)

<a id="stockmarketsummary"></a>

## StockMarketSummary

```go
func StockMarketSummary() (dataframe.DataFrame, error)
```

StockMarketSummary 市场汇总数据（沪深合计）

[源码](../stock/stock_summary.go)

<a id="stocknewcninfo"></a>

## StockNewCninfo

```go
func StockNewCninfo() (dataframe.DataFrame, error)
```

StockNewCninfo 巨潮资讯-新股发行

[源码](../stock/stock_ipo_dividend.go)

<a id="stocknewghcninfo"></a>

## StockNewGhCninfo

```go
func StockNewGhCninfo() (dataframe.DataFrame, error)
```

StockNewGhCninfo 巨潮资讯-新股过会数据

[源码](../stock/stock_new_cninfo.go)

<a id="stocknewipocninfo"></a>

## StockNewIpoCninfo

```go
func StockNewIpoCninfo() (dataframe.DataFrame, error)
```

StockNewIpoCninfo 巨潮资讯-新股IPO数据

[源码](../stock/stock_new_cninfo.go)

<a id="stocknewscx"></a>

## StockNewsCx

```go
func StockNewsCx(symbol string) (dataframe.DataFrame, error)
```

StockNewsCx 财联社-电报 symbol: 新闻类型 "全部", "A股", "港股", "美股", "基金", "外汇"

[源码](../stock/stock_news_cx.go)

<a id="stocknewsem"></a>

## StockNewsEm

```go
func StockNewsEm(symbol string) (dataframe.DataFrame, error)
```

StockNewsEm 东方财富-股票新闻

[源码](../stock/stock_xq.go)

<a id="stockprofilecninfo"></a>

## StockProfileCninfo

```go
func StockProfileCninfo(symbol string) (dataframe.DataFrame, error)
```

StockProfileCninfo 巨潮资讯-公司档案

[源码](../stock/stock_industry_cninfo.go)

<a id="stockprofiledetailem"></a>

## StockProfileDetailEm

```go
func StockProfileDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockProfileDetailEm 东方财富-股票详细档案

[源码](../stock/stock_profile_em.go)

<a id="stockprofileem"></a>

## StockProfileEm

```go
func StockProfileEm(symbol string) (dataframe.DataFrame, error)
```

StockProfileEm 东方财富-股票档案

[源码](../stock/stock_profile_em.go)

<a id="stockqsjyem"></a>

## StockQsJyEm

```go
func StockQsJyEm() (dataframe.DataFrame, error)
```

StockQsJyEm 东方财富-强势股票

[源码](../stock/stock_zh_a_special.go)

<a id="stockrankforecast"></a>

## StockRankForecast

```go
func StockRankForecast(symbol string) (dataframe.DataFrame, error)
```

StockRankForecast 机构评级预测

[源码](../stock/stock_comparison.go)

<a id="stockrankforecastcninfo"></a>

## StockRankForecastCninfo

```go
func StockRankForecastCninfo(date string) (dataframe.DataFrame, error)
```

StockRankForecastCninfo 巨潮资讯-数据中心-评级预测 date: 日期 YYYYMMDD

[源码](../stock/stock_rank_forecast.go)

<a id="stockrepurchaseem"></a>

## StockRepurchaseEm

```go
func StockRepurchaseEm() (dataframe.DataFrame, error)
```

StockRepurchaseEm 东方财富-股票回购

[源码](../stock/stock_ipo_dividend.go)

<a id="stocksectorcodenameem"></a>

## StockSectorCodeNameEm

```go
func StockSectorCodeNameEm(sectorType string) ([]StockCodeName, error)
```

StockSectorCodeNameEm 获取板块代码名称列表（东方财富数据源）

参数:

  - sectorType: 板块类型，"concept"(概念板块) 或 "industry"(行业板块)

返回:

  - \[]StockCodeName: 板块代码名称列表
  - error: 错误信息

[源码](../stock/stock_info.go)

<a id="stocksharechangecninfo"></a>

## StockShareChangeCninfo

```go
func StockShareChangeCninfo(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockShareChangeCninfo 巨潮资讯-股本变动 symbol: 股票代码 startDate: 开始日期 YYYYMMDD endDate: 结束日期 YYYYMMDD

[源码](../stock/stock_share_changes_cninfo.go)

<a id="stocksharechangesem"></a>

## StockShareChangesEm

```go
func StockShareChangesEm(symbol string) (dataframe.DataFrame, error)
```

StockShareChangesEm 东方财富-股本变动

[源码](../stock/stock_share_hold.go)

<a id="stockshareholdem"></a>

## StockShareHoldEm

```go
func StockShareHoldEm(symbol string) (dataframe.DataFrame, error)
```

StockShareHoldEm 东方财富-股东持股

[源码](../stock/stock_share_hold.go)

<a id="stockssesummary"></a>

## StockSseSummary

```go
func StockSseSummary() (dataframe.DataFrame, error)
```

StockSseSummary 上交所市场汇总数据

[源码](../stock/stock_summary.go)

<a id="stockstopem"></a>

## StockStopEm

```go
func StockStopEm() (dataframe.DataFrame, error)
```

StockStopEm 东方财富-停牌股票

[源码](../stock/stock_stop.go)

<a id="stockszsesummary"></a>

## StockSzseSummary

```go
func StockSzseSummary() (dataframe.DataFrame, error)
```

StockSzseSummary 深交所市场汇总数据

[源码](../stock/stock_summary.go)

<a id="stockusdailyem"></a>

## StockUsDailyEm

```go
func StockUsDailyEm(code, startDate, endDate, adjust string) ([]StockKLine, error)
```

StockUsDailyEm 获取美股历史K线（东方财富数据源）

参数:

  - code: 美股代码，如 "AAPL"
  - startDate: 开始日期，格式 "20240101"
  - endDate: 结束日期，格式 "20240131"
  - adjust: 复权类型，"qfq"(前复权), "hfq"(后复权), ""(不复权)

返回:

  - \[]StockKLine: K线数据列表
  - error: 错误信息

[源码](../stock/stock_us.go)

<a id="stockusfamousem"></a>

## StockUsFamousEm

```go
func StockUsFamousEm() (dataframe.DataFrame, error)
```

StockUsFamousEm 东方财富-美股知名股票

[源码](../stock/stock_us_famous.go)

<a id="stockusfamoussina"></a>

## StockUsFamousSina

```go
func StockUsFamousSina(symbol string) (dataframe.DataFrame, error)
```

StockUsFamousSina 新浪美股知名股票

[源码](../stock/stock_us_sina.go)

<a id="stockushistsina"></a>

## StockUsHistSina

```go
func StockUsHistSina(symbol, period, adjust string) (dataframe.DataFrame, error)
```

StockUsHistSina 新浪美股历史数据

[源码](../stock/stock_us_sina.go)

<a id="stockusjs"></a>

## StockUsJs

```go
func StockUsJs(symbol string) (dataframe.DataFrame, error)
```

StockUsJs 新浪美股JavaScript数据

[源码](../stock/stock_us_js.go)

<a id="stockusjssina"></a>

## StockUsJsSina

```go
func StockUsJsSina(symbol string) (dataframe.DataFrame, error)
```

StockUsJsSina 新浪美股JavaScript数据

[源码](../stock/stock_tick_tx.go)

<a id="stockuspink"></a>

## StockUsPink

```go
func StockUsPink() (dataframe.DataFrame, error)
```

StockUsPink 美股粉单市场

[源码](../stock/stock_us_pink.go)

<a id="stockuspinksina"></a>

## StockUsPinkSina

```go
func StockUsPinkSina() (dataframe.DataFrame, error)
```

StockUsPinkSina 新浪美股粉单市场

[源码](../stock/stock_us_sina.go)

<a id="stockusspotem"></a>

## StockUsSpotEm

```go
func StockUsSpotEm() ([]USStockQuote, error)
```

StockUsSpotEm 获取美股实时行情（东方财富数据源）

返回:

  - \[]USStockQuote: 美股行情列表
  - error: 错误信息

[源码](../stock/stock_us.go)

<a id="stockusspotsina"></a>

## StockUsSpotSina

```go
func StockUsSpotSina(symbol string) (dataframe.DataFrame, error)
```

StockUsSpotSina 新浪美股实时行情

[源码](../stock/stock_us_sina.go)

<a id="stockweibonlp"></a>

## StockWeiboNlp

```go
func StockWeiboNlp(symbol string) (dataframe.DataFrame, error)
```

StockWeiboNlp 微博股票情感分析

[源码](../stock/stock_xq.go)

<a id="stockxqcomments"></a>

## StockXqComments

```go
func StockXqComments(symbol string) (dataframe.DataFrame, error)
```

StockXqComments 雪球-股票评论

[源码](../stock/stock_xq.go)

<a id="stockxqhot"></a>

## StockXqHot

```go
func StockXqHot() (dataframe.DataFrame, error)
```

StockXqHot 雪球-热门股票

[源码](../stock/stock_xq.go)

<a id="stockzbpoolem"></a>

## StockZbPoolEm

```go
func StockZbPoolEm(date string) (dataframe.DataFrame, error)
```

StockZbPoolEm 东方财富-炸板池

[源码](../stock/stock_zh_a_special.go)

<a id="stockzhahist"></a>

## StockZhAHist

```go
func StockZhAHist(code, period, startDate, endDate, adjust string) ([]StockKLine, error)
```

StockZhAHist 获取 A 股历史 K 线数据

参数:

  - code: 股票代码，如 "000001"
  - period: 周期，"daily"(日K), "weekly"(周K), "monthly"(月K)
  - startDate: 开始日期，格式 "20240101"
  - endDate: 结束日期，格式 "20240115"
  - adjust: 复权类型，"qfq"(前复权), "hfq"(后复权), ""(不复权)

返回:

  - \[]StockKLine: K线数据列表
  - error: 错误信息

[源码](../stock/stock_zh_a_hist.go)

<a id="stockzhahistsina"></a>

## StockZhAHistSina

```go
func StockZhAHistSina(symbol, period, adjust string) (dataframe.DataFrame, error)
```

StockZhAHistSina 新浪A股历史数据

[源码](../stock/stock_zh_a_sina.go)

<a id="stockzhaminutesina"></a>

## StockZhAMinuteSina

```go
func StockZhAMinuteSina(symbol string) (dataframe.DataFrame, error)
```

StockZhAMinuteSina 新浪A股分时数据

[源码](../stock/stock_zh_a_sina.go)

<a id="stockzhaspotem"></a>

## StockZhASpotEm

```go
func StockZhASpotEm() ([]StockQuote, error)
```

StockZhASpotEm 获取 A 股实时行情（东方财富数据源）

返回:

  - \[]StockQuote: 股票行情列表
  - error: 错误信息

[源码](../stock/stock_zh_a_spot_em.go)

<a id="stockzhaspotsina"></a>

## StockZhASpotSina

```go
func StockZhASpotSina() (dataframe.DataFrame, error)
```

StockZhASpotSina 新浪A股实时行情

[源码](../stock/stock_zh_a_sina.go)

<a id="stockzhaticksina"></a>

## StockZhATickSina

```go
func StockZhATickSina(symbol, date string) (dataframe.DataFrame, error)
```

StockZhATickSina 新浪A股逐笔数据

[源码](../stock/stock_zh_a_sina.go)

<a id="stockzhaticktx"></a>

## StockZhATickTx

```go
func StockZhATickTx(symbol, date string) (dataframe.DataFrame, error)
```

StockZhATickTx 腾讯-A股逐笔数据

[源码](../stock/stock_tick_tx.go)

<a id="stockzhahdaily"></a>

## StockZhAhDaily

```go
func StockZhAhDaily(symbol, startDate, endDate, adjust string) (dataframe.DataFrame, error)
```

StockZhAhDaily A+H股历史行情 symbol: 股票代码 startDate: 开始日期 YYYYMMDD endDate: 结束日期 YYYYMMDD adjust: 复权类型 "", "qfq", "hfq"

[源码](../stock/stock_zh_ah_tx.go)

<a id="stockzhahname"></a>

## StockZhAhName

```go
func StockZhAhName() (dataframe.DataFrame, error)
```

StockZhAhName A+H股名称列表

[源码](../stock/stock_zh_ah_tx.go)

<a id="stockzhahspot"></a>

## StockZhAhSpot

```go
func StockZhAhSpot() (dataframe.DataFrame, error)
```

StockZhAhSpot A+H股实时行情

[源码](../stock/stock_zh_ah_tx.go)

<a id="stockzhahtx"></a>

## StockZhAhTx

```go
func StockZhAhTx() (dataframe.DataFrame, error)
```

StockZhAhTx 腾讯-AH股对比

[源码](../stock/stock_comparison.go)

<a id="stockzhbhistsina"></a>

## StockZhBHistSina

```go
func StockZhBHistSina(symbol, period, adjust string) (dataframe.DataFrame, error)
```

StockZhBHistSina 新浪B股历史数据

[源码](../stock/stock_zh_b_sina.go)

<a id="stockzhbspotsina"></a>

## StockZhBSpotSina

```go
func StockZhBSpotSina() (dataframe.DataFrame, error)
```

StockZhBSpotSina 新浪B股实时行情

[源码](../stock/stock_zh_b_sina.go)

<a id="stockzhcomparisonem"></a>

## StockZhComparisonEm

```go
func StockZhComparisonEm(symbols string) (dataframe.DataFrame, error)
```

StockZhComparisonEm 东方财富-A股对比

[源码](../stock/stock_comparison.go)

<a id="stockzhdupontcomparisonem"></a>

## StockZhDupontComparisonEm

```go
func StockZhDupontComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockZhDupontComparisonEm 东方财富-A股-个股-杜邦分析对比 symbol: 股票代码

[源码](../stock/stock_zh_comparison_em.go)

<a id="stockzhgrowthcomparisonem"></a>

## StockZhGrowthComparisonEm

```go
func StockZhGrowthComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockZhGrowthComparisonEm 东方财富-A股-个股-成长性对比 symbol: 股票代码

[源码](../stock/stock_zh_comparison_em.go)

<a id="stockzhkcbhistsina"></a>

## StockZhKcbHistSina

```go
func StockZhKcbHistSina(symbol, period, adjust string) (dataframe.DataFrame, error)
```

StockZhKcbHistSina 新浪科创板历史数据

[源码](../stock/stock_zh_kcb_sina.go)

<a id="stockzhkcbspotsina"></a>

## StockZhKcbSpotSina

```go
func StockZhKcbSpotSina() (dataframe.DataFrame, error)
```

StockZhKcbSpotSina 新浪科创板实时行情

[源码](../stock/stock_zh_kcb_sina.go)

<a id="stockzhscalecomparisonem"></a>

## StockZhScaleComparisonEm

```go
func StockZhScaleComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockZhScaleComparisonEm 东方财富-A股-个股-规模对比 symbol: 股票代码

[源码](../stock/stock_zh_comparison_em.go)

<a id="stockzhvaluationcomparisonem"></a>

## StockZhValuationComparisonEm

```go
func StockZhValuationComparisonEm(symbol string) (dataframe.DataFrame, error)
```

StockZhValuationComparisonEm 东方财富-A股-个股-估值对比 symbol: 股票代码

[源码](../stock/stock_zh_comparison_em.go)

<a id="stockztpoolem"></a>

## StockZtPoolEm

```go
func StockZtPoolEm(date string) (dataframe.DataFrame, error)
```

StockZtPoolEm 东方财富-涨停板池

[源码](../stock/stock_zh_a_special.go)

<a id="validatestockcode"></a>

## ValidateStockCode

```go
func ValidateStockCode(code string) bool
```

ValidateStockCode 验证股票代码格式

[源码](../stock/cons.go)
