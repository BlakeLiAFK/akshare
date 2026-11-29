<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# stock_feature

[API 索引](README.md) · [Go 源码](../stock_feature) · [维护说明](maintenance.md)

## 目录

- [`GetCookieCsrf`](#getcookiecsrf)
- [`GetTokenLg`](#gettokenlg)
- [`StockAAllPb`](#stockaallpb)
- [`StockABelowNetAssetStatistics`](#stockabelownetassetstatistics)
- [`StockACongestionLg`](#stockacongestionlg)
- [`StockAGxlLg`](#stockagxllg)
- [`StockAHighLow`](#stockahighlow)
- [`StockAHighLowStatistics`](#stockahighlowstatistics)
- [`StockAIndicator`](#stockaindicator)
- [`StockAPb`](#stockapb)
- [`StockAPe`](#stockape)
- [`StockAPeAndPb`](#stockapeandpb)
- [`StockATtmLyr`](#stockattmlyr)
- [`StockAccountEm`](#stockaccountem)
- [`StockAccountStatisticsEm`](#stockaccountstatisticsem)
- [`StockAnalystDetailEm`](#stockanalystdetailem)
- [`StockAnalystEm`](#stockanalystem)
- [`StockBjASpotEm`](#stockbjaspotem)
- [`StockBoardChangeEm`](#stockboardchangeem)
- [`StockBoardConceptConstThs`](#stockboardconceptconstths)
- [`StockBoardConceptThs`](#stockboardconceptths)
- [`StockBoardIndustryConstThs`](#stockboardindustryconstths)
- [`StockBoardIndustryThs`](#stockboardindustryths)
- [`StockBuffettIndexLg`](#stockbuffettindexlg)
- [`StockChangesEm`](#stockchangesem)
- [`StockClassifyConstSina`](#stockclassifyconstsina)
- [`StockClassifySina`](#stockclassifysina)
- [`StockCommentEm`](#stockcommentem)
- [`StockConceptConstFutu`](#stockconceptconstfutu)
- [`StockConceptFutu`](#stockconceptfutu)
- [`StockCybASpotEm`](#stockcybaspotem)
- [`StockCyqDetailEm`](#stockcyqdetailem)
- [`StockCyqEm`](#stockcyqem)
- [`StockDisclosureCninfo`](#stockdisclosurecninfo)
- [`StockDtPoolEm`](#stockdtpoolem)
- [`StockDxsylEm`](#stockdxsylem)
- [`StockEbsLg`](#stockebslg)
- [`StockEsgMsciSina`](#stockesgmscisina)
- [`StockEsgRateSina`](#stockesgratesina)
- [`StockEsgRftSina`](#stockesgrftsina)
- [`StockEsgZdSina`](#stockesgzdsina)
- [`StockFhpsDetailEm`](#stockfhpsdetailem)
- [`StockFhpsDetailThs`](#stockfhpsdetailths)
- [`StockFhpsEm`](#stockfhpsem)
- [`StockFundFlow`](#stockfundflow)
- [`StockFundFlowIndividual`](#stockfundflowindividual)
- [`StockGddhEm`](#stockgddhem)
- [`StockGdfxFreeHoldingAnalyseEm`](#stockgdfxfreeholdinganalyseem)
- [`StockGdfxFreeHoldingDetailEm`](#stockgdfxfreeholdingdetailem)
- [`StockGdfxFreeHoldingStatisticsEm`](#stockgdfxfreeholdingstatisticsem)
- [`StockGdfxHoldingAnalyseEm`](#stockgdfxholdinganalyseem)
- [`StockGdfxHoldingDetailEm`](#stockgdfxholdingdetailem)
- [`StockGdfxHoldingStatisticsEm`](#stockgdfxholdingstatisticsem)
- [`StockGgcgEm`](#stockggcgem)
- [`StockGpzyDetailEm`](#stockgpzydetailem)
- [`StockGpzyEm`](#stockgpzyem)
- [`StockGpzyPledgeRatioEm`](#stockgpzypledgeratioem)
- [`StockGpzyProfileEm`](#stockgpzyprofileem)
- [`StockHistEm`](#stockhistem)
- [`StockHkGgtComponentsEm`](#stockhkggtcomponentsem)
- [`StockHkIndicatorEniu`](#stockhkindicatoreniu)
- [`StockHkValuationBaidu`](#stockhkvaluationbaidu)
- [`StockHotDealXq`](#stockhotdealxq)
- [`StockHotFollowXq`](#stockhotfollowxq)
- [`StockHotTweetXq`](#stockhottweetxq)
- [`StockHotXq`](#stockhotxq)
- [`StockHsgtEmFlow`](#stockhsgtemflow)
- [`StockHsgtExchangeRate`](#stockhsgtexchangerate)
- [`StockHsgtFundFlowSummaryEm`](#stockhsgtfundflowsummaryem)
- [`StockHsgtFundMinEm`](#stockhsgtfundminem)
- [`StockHsgtHoldStockEm`](#stockhsgtholdstockem)
- [`StockHsgtMinEm`](#stockhsgtminem)
- [`StockHsgtSpotEm`](#stockhsgtspotem)
- [`StockInfoChange`](#stockinfochange)
- [`StockInfoCjzcEm`](#stockinfocjzcem)
- [`StockInfoGlobalCls`](#stockinfoglobalcls)
- [`StockInfoGlobalEm`](#stockinfoglobalem)
- [`StockInfoGlobalFutu`](#stockinfoglobalfutu)
- [`StockInfoGlobalSina`](#stockinfoglobalsina)
- [`StockInfoGlobalThs`](#stockinfoglobalths)
- [`StockInnerTradeXq`](#stockinnertradexq)
- [`StockIrmCninfo`](#stockirmcninfo)
- [`StockJgdyDetailEm`](#stockjgdydetailem)
- [`StockJgdyEm`](#stockjgdyem)
- [`StockKcbASpotEm`](#stockkcbaspotem)
- [`StockLhYybCapital`](#stocklhyybcapital)
- [`StockLhYybControl`](#stocklhyybcontrol)
- [`StockLhYybMost`](#stocklhyybmost)
- [`StockLhbDetailEm`](#stocklhbdetailem)
- [`StockLhbGgtjSina`](#stocklhbggtjsina)
- [`StockLhbJgmmtjEm`](#stocklhbjgmmtjem)
- [`StockLhbJgstatisticEm`](#stocklhbjgstatisticem)
- [`StockLhbStockDetailEm`](#stocklhbstockdetailem)
- [`StockLhbStockStatisticEm`](#stocklhbstockstatisticem)
- [`StockLhbTraderstatisticEm`](#stocklhbtraderstatisticem)
- [`StockLhbYybDetailEm`](#stocklhbyybdetailem)
- [`StockLhbYybphEm`](#stocklhbyybphem)
- [`StockMarginAccountInfo`](#stockmarginaccountinfo)
- [`StockMarginEm`](#stockmarginem)
- [`StockMarginSse`](#stockmarginsse)
- [`StockMarginSzse`](#stockmarginszse)
- [`StockMarketActivityLegu`](#stockmarketactivitylegu)
- [`StockNewSpotEm`](#stocknewspotem)
- [`StockPankouEm`](#stockpankouem)
- [`StockPgEm`](#stockpgem)
- [`StockQbzfEm`](#stockqbzfem)
- [`StockQsjyEm`](#stockqsjyem)
- [`StockRankCxdThs`](#stockrankcxdths)
- [`StockRankCxflThs`](#stockrankcxflths)
- [`StockRankCxgThs`](#stockrankcxgths)
- [`StockRankCxslThs`](#stockrankcxslths)
- [`StockRankLjqdThs`](#stockrankljqdths)
- [`StockRankLjqsThs`](#stockrankljqsths)
- [`StockRankLxszThs`](#stockranklxszths)
- [`StockRankLxxdThs`](#stockranklxxdths)
- [`StockRankXstpThs`](#stockrankxstpths)
- [`StockRankXxtpThs`](#stockrankxxtpths)
- [`StockRankXzjpThs`](#stockrankxzjpths)
- [`StockReportDisclosure`](#stockreportdisclosure)
- [`StockReportEm`](#stockreportem)
- [`StockResearchReportEm`](#stockresearchreportem)
- [`StockSgtReferenceExchangeRateSse`](#stocksgtreferenceexchangeratesse)
- [`StockSgtReferenceExchangeRateSzse`](#stocksgtreferenceexchangerateszse)
- [`StockSgtSettlementExchangeRateSse`](#stocksgtsettlementexchangeratesse)
- [`StockSgtSettlementExchangeRateSzse`](#stocksgtsettlementexchangerateszse)
- [`StockShASpotEm`](#stockshaspotem)
- [`StockSnsSseinfo`](#stocksnssseinfo)
- [`StockSyEm`](#stocksyem)
- [`StockSzASpotEm`](#stockszaspotem)
- [`StockTfpEm`](#stocktfpem)
- [`StockThreeReportEm`](#stockthreereportem)
- [`StockUsValuationBaidu`](#stockusvaluationbaidu)
- [`StockValueEm`](#stockvalueem)
- [`StockYjbbEm`](#stockyjbbem)
- [`StockYjkbEm`](#stockyjkbem)
- [`StockYjygEm`](#stockyjygem)
- [`StockYzxdrEm`](#stockyzxdrem)
- [`StockZbPoolEm`](#stockzbpoolem)
- [`StockZdhtmxEm`](#stockzdhtmxem)
- [`StockZhAGdhs`](#stockzhagdhs)
- [`StockZhAGdhsDetailEm`](#stockzhagdhsdetailem)
- [`StockZhAHistTx`](#stockzhahisttx)
- [`StockZhASpotEm`](#stockzhaspotem)
- [`StockZhBSpotEm`](#stockzhbspotem)
- [`StockZhValuationBaidu`](#stockzhvaluationbaidu)
- [`StockZhVoteBaidu`](#stockzhvotebaidu)
- [`StockZtPoolEm`](#stockztpoolem)
- [`StockZtPoolPreviousEm`](#stockztpoolpreviousem)

<a id="getcookiecsrf"></a>

## GetCookieCsrf

```go
func GetCookieCsrf(pageURL string) (map[string]string, error)
```

GetCookieCsrf 获取乐咕的 Cookie 和 CSRF Token

[源码](../stock_feature/stock_feature_indicator.go)

<a id="gettokenlg"></a>

## GetTokenLg

```go
func GetTokenLg() string
```

GetTokenLg 生成乐咕的 token

[源码](../stock_feature/stock_feature_indicator.go)

<a id="stockaallpb"></a>

## StockAAllPb

```go
func StockAAllPb() (dataframe.DataFrame, error)
```

StockAAllPb 全部A股-等权重市净率、中位数市净率

[源码](../stock_feature/stock_all_pb.go)

<a id="stockabelownetassetstatistics"></a>

## StockABelowNetAssetStatistics

```go
func StockABelowNetAssetStatistics() (dataframe.DataFrame, error)
```

StockABelowNetAssetStatistics A股破净股统计

[源码](../stock_feature/stock_a_below_net_asset_statistics.go)

<a id="stockacongestionlg"></a>

## StockACongestionLg

```go
func StockACongestionLg() (dataframe.DataFrame, error)
```

StockACongestionLg 乐估乐股-筹码拥挤度

[源码](../stock_feature/stock_congestion_lg.go)

<a id="stockagxllg"></a>

## StockAGxlLg

```go
func StockAGxlLg() (dataframe.DataFrame, error)
```

StockAGxlLg 乐估乐股-股息率

[源码](../stock_feature/stock_gxl_lg.go)

<a id="stockahighlow"></a>

## StockAHighLow

```go
func StockAHighLow(market string) (dataframe.DataFrame, error)
```

StockAHighLow A股新高新低统计

[源码](../stock_feature/stock_a_pe_pb.go)

<a id="stockahighlowstatistics"></a>

## StockAHighLowStatistics

```go
func StockAHighLowStatistics(symbol string) (dataframe.DataFrame, error)
```

StockAHighLowStatistics 乐咕乐股-创新高、新低的股票数量 [https://www.legulegu.com/stockdata/high-low-statistics](https://www.legulegu.com/stockdata/high-low-statistics) symbol: choice of {"all", "sz50", "hs300", "zz500"}

[源码](../stock_feature/stock_a_high_low_statistics.go)

<a id="stockaindicator"></a>

## StockAIndicator

```go
func StockAIndicator(symbol string) (dataframe.DataFrame, error)
```

StockAIndicator A股指标数据

[源码](../stock_feature/stock_a_indicator.go)

<a id="stockapb"></a>

## StockAPb

```go
func StockAPb(market string) (dataframe.DataFrame, error)
```

StockAPb A股市净率 market: 市场 "全部A股", "沪深300", "中证500", "上证50"

[源码](../stock_feature/stock_a_pe_and_pb.go)

<a id="stockape"></a>

## StockAPe

```go
func StockAPe(market string) (dataframe.DataFrame, error)
```

StockAPe A股市盈率 market: 市场 "全部A股", "沪深300", "中证500", "上证50"

[源码](../stock_feature/stock_a_pe_and_pb.go)

<a id="stockapeandpb"></a>

## StockAPeAndPb

```go
func StockAPeAndPb(symbol string) (dataframe.DataFrame, error)
```

StockAPeAndPb A股市盈率和市净率

[源码](../stock_feature/stock_a_pe_pb.go)

<a id="stockattmlyr"></a>

## StockATtmLyr

```go
func StockATtmLyr() (dataframe.DataFrame, error)
```

StockATtmLyr A股滚动市盈率

[源码](../stock_feature/stock_ttm_lyr.go)

<a id="stockaccountem"></a>

## StockAccountEm

```go
func StockAccountEm() (dataframe.DataFrame, error)
```

StockAccountEm 东方财富-股票开户数

[源码](../stock_feature/stock_account_em.go)

<a id="stockaccountstatisticsem"></a>

## StockAccountStatisticsEm

```go
func StockAccountStatisticsEm() ([]StockAccountStatisticsItem, error)
```

StockAccountStatisticsEm 东方财富网-数据中心-特色数据-股票账户统计

[源码](../stock_feature/stock_feature_account_em.go)

<a id="stockanalystdetailem"></a>

## StockAnalystDetailEm

```go
func StockAnalystDetailEm(analystId string) (dataframe.DataFrame, error)
```

StockAnalystDetailEm 东方财富-分析师详情

[源码](../stock_feature/stock_analyst_em.go)

<a id="stockanalystem"></a>

## StockAnalystEm

```go
func StockAnalystEm(year string) (dataframe.DataFrame, error)
```

StockAnalystEm 东方财富-分析师排名

[源码](../stock_feature/stock_analyst_em.go)

<a id="stockbjaspotem"></a>

## StockBjASpotEm

```go
func StockBjASpotEm() ([]StockSpotItem, error)
```

StockBjASpotEm 东方财富网-北 A 股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockboardchangeem"></a>

## StockBoardChangeEm

```go
func StockBoardChangeEm() ([]StockBoardChangeItem, error)
```

StockBoardChangeEm 东方财富-行情中心-当日板块异动详情

[源码](../stock_feature/stock_feature_pankou_em.go)

<a id="stockboardconceptconstths"></a>

## StockBoardConceptConstThs

```go
func StockBoardConceptConstThs(symbol string) (dataframe.DataFrame, error)
```

StockBoardConceptConstThs 同花顺概念板块成分股

[源码](../stock_feature/stock_board_concept_ths.go)

<a id="stockboardconceptths"></a>

## StockBoardConceptThs

```go
func StockBoardConceptThs() (dataframe.DataFrame, error)
```

StockBoardConceptThs 同花顺概念板块

[源码](../stock_feature/stock_board_concept_ths.go)

<a id="stockboardindustryconstths"></a>

## StockBoardIndustryConstThs

```go
func StockBoardIndustryConstThs(symbol string) (dataframe.DataFrame, error)
```

StockBoardIndustryConstThs 同花顺行业板块成分股

[源码](../stock_feature/stock_board_industry_ths.go)

<a id="stockboardindustryths"></a>

## StockBoardIndustryThs

```go
func StockBoardIndustryThs() (dataframe.DataFrame, error)
```

StockBoardIndustryThs 同花顺行业板块

[源码](../stock_feature/stock_board_industry_ths.go)

<a id="stockbuffettindexlg"></a>

## StockBuffettIndexLg

```go
func StockBuffettIndexLg() (dataframe.DataFrame, error)
```

StockBuffettIndexLg 乐估乐股-底部研究-巴菲特指标

[源码](../stock_feature/stock_buffett_index_lg.go)

<a id="stockchangesem"></a>

## StockChangesEm

```go
func StockChangesEm(symbol string) ([]StockChangesItem, error)
```

StockChangesEm 东方财富-行情中心-盘口异动 symbol: 异动类型，可选 "火箭发射", "快速反弹", "大笔买入", "封涨停板", "打开跌停板", "有大买盘",

[源码](../stock_feature/stock_feature_pankou_em.go)

<a id="stockclassifyconstsina"></a>

## StockClassifyConstSina

```go
func StockClassifyConstSina(symbol string) (dataframe.DataFrame, error)
```

StockClassifyConstSina 新浪-行业成分股

[源码](../stock_feature/stock_classify_sina.go)

<a id="stockclassifysina"></a>

## StockClassifySina

```go
func StockClassifySina() (dataframe.DataFrame, error)
```

StockClassifySina 新浪-行业分类

[源码](../stock_feature/stock_classify_sina.go)

<a id="stockcommentem"></a>

## StockCommentEm

```go
func StockCommentEm() (dataframe.DataFrame, error)
```

StockCommentEm 东方财富-千股千评

[源码](../stock_feature/stock_comment_em.go)

<a id="stockconceptconstfutu"></a>

## StockConceptConstFutu

```go
func StockConceptConstFutu(symbol string) (dataframe.DataFrame, error)
```

StockConceptConstFutu 富途-概念板块成分股

[源码](../stock_feature/stock_concept_futu.go)

<a id="stockconceptfutu"></a>

## StockConceptFutu

```go
func StockConceptFutu() (dataframe.DataFrame, error)
```

StockConceptFutu 富途-概念板块

[源码](../stock_feature/stock_concept_futu.go)

<a id="stockcybaspotem"></a>

## StockCybASpotEm

```go
func StockCybASpotEm() ([]StockSpotItem, error)
```

StockCybASpotEm 东方财富网-创业板-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockcyqdetailem"></a>

## StockCyqDetailEm

```go
func StockCyqDetailEm(symbol, date string) (dataframe.DataFrame, error)
```

StockCyqDetailEm 东方财富-筹码分布详情

[源码](../stock_feature/stock_cyq_em.go)

<a id="stockcyqem"></a>

## StockCyqEm

```go
func StockCyqEm(symbol string) (dataframe.DataFrame, error)
```

StockCyqEm 东方财富-筹码分布

[源码](../stock_feature/stock_cyq_em.go)

<a id="stockdisclosurecninfo"></a>

## StockDisclosureCninfo

```go
func StockDisclosureCninfo(symbol, category string) (dataframe.DataFrame, error)
```

StockDisclosureCninfo 巨潮资讯-信息披露

[源码](../stock_feature/stock_disclosure_cninfo.go)

<a id="stockdtpoolem"></a>

## StockDtPoolEm

```go
func StockDtPoolEm(date string) ([]StockDtPoolItem, error)
```

StockDtPoolEm 东方财富网-行情中心-涨停板行情-跌停股池 date: 交易日，格式 "20240415"

[源码](../stock_feature/stock_feature_ztb_em.go)

<a id="stockdxsylem"></a>

## StockDxsylEm

```go
func StockDxsylEm(date string) (dataframe.DataFrame, error)
```

StockDxsylEm 东方财富-打新收益率 date: 日期 YYYYMMDD

[源码](../stock_feature/stock_dxsyl_em.go)

<a id="stockebslg"></a>

## StockEbsLg

```go
func StockEbsLg() (dataframe.DataFrame, error)
```

StockEbsLg 乐估乐股-情绪择时指标

[源码](../stock_feature/stock_ebs_lg.go)

<a id="stockesgmscisina"></a>

## StockEsgMsciSina

```go
func StockEsgMsciSina() (dataframe.DataFrame, error)
```

StockEsgMsciSina 新浪财经-ESG-MSCI评级

[源码](../stock_feature/stock_esg_sina.go)

<a id="stockesgratesina"></a>

## StockEsgRateSina

```go
func StockEsgRateSina() (dataframe.DataFrame, error)
```

StockEsgRateSina 新浪财经-ESG评级

[源码](../stock_feature/stock_esg_sina.go)

<a id="stockesgrftsina"></a>

## StockEsgRftSina

```go
func StockEsgRftSina() (dataframe.DataFrame, error)
```

StockEsgRftSina 新浪财经-ESG-RFT评级

[源码](../stock_feature/stock_esg_sina.go)

<a id="stockesgzdsina"></a>

## StockEsgZdSina

```go
func StockEsgZdSina() (dataframe.DataFrame, error)
```

StockEsgZdSina 新浪财经-ESG-中登评级

[源码](../stock_feature/stock_esg_sina.go)

<a id="stockfhpsdetailem"></a>

## StockFhpsDetailEm

```go
func StockFhpsDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockFhpsDetailEm 东方财富-分红配送详情 symbol: 股票代码

[源码](../stock_feature/stock_fhps_em.go)

<a id="stockfhpsdetailths"></a>

## StockFhpsDetailThs

```go
func StockFhpsDetailThs(symbol string) (dataframe.DataFrame, error)
```

StockFhpsDetailThs 同花顺-分红派息详情 symbol: 股票代码

[源码](../stock_feature/stock_fhps_ths.go)

<a id="stockfhpsem"></a>

## StockFhpsEm

```go
func StockFhpsEm(date string) (dataframe.DataFrame, error)
```

StockFhpsEm 东方财富-分红配送 date: 日期 YYYYMMDD

[源码](../stock_feature/stock_fhps_em.go)

<a id="stockfundflow"></a>

## StockFundFlow

```go
func StockFundFlow(sector string) (dataframe.DataFrame, error)
```

StockFundFlow 板块资金流向

[源码](../stock_feature/stock_fund_flow.go)

<a id="stockfundflowindividual"></a>

## StockFundFlowIndividual

```go
func StockFundFlowIndividual(symbol string) (dataframe.DataFrame, error)
```

StockFundFlowIndividual 个股资金流向

[源码](../stock_feature/stock_fund_flow.go)

<a id="stockgddhem"></a>

## StockGddhEm

```go
func StockGddhEm() (dataframe.DataFrame, error)
```

StockGddhEm 东方财富网-数据中心-股东大会

[源码](../stock_feature/stock_gddh_em.go)

<a id="stockgdfxfreeholdinganalyseem"></a>

## StockGdfxFreeHoldingAnalyseEm

```go
func StockGdfxFreeHoldingAnalyseEm(symbol string) (dataframe.DataFrame, error)
```

StockGdfxFreeHoldingAnalyseEm 东方财富-股东分析-流通股持股分析 symbol: 股票代码

[源码](../stock_feature/stock_gdfx_em.go)

<a id="stockgdfxfreeholdingdetailem"></a>

## StockGdfxFreeHoldingDetailEm

```go
func StockGdfxFreeHoldingDetailEm(date string) (dataframe.DataFrame, error)
```

StockGdfxFreeHoldingDetailEm 东方财富-股东分析-流通股持股明细 date: 日期 YYYYMMDD

[源码](../stock_feature/stock_gdfx_em.go)

<a id="stockgdfxfreeholdingstatisticsem"></a>

## StockGdfxFreeHoldingStatisticsEm

```go
func StockGdfxFreeHoldingStatisticsEm(date string) ([]StockGdfxHoldingItem, error)
```

StockGdfxFreeHoldingStatisticsEm 东方财富网-数据中心-股东分析-股东持股统计-十大流通股东 date: 报告期，格式 "20210630"

[源码](../stock_feature/stock_feature_gdfx_em.go)

<a id="stockgdfxholdinganalyseem"></a>

## StockGdfxHoldingAnalyseEm

```go
func StockGdfxHoldingAnalyseEm(symbol string) (dataframe.DataFrame, error)
```

StockGdfxHoldingAnalyseEm 东方财富-股东分析-持股分析 symbol: 股票代码

[源码](../stock_feature/stock_gdfx_em.go)

<a id="stockgdfxholdingdetailem"></a>

## StockGdfxHoldingDetailEm

```go
func StockGdfxHoldingDetailEm(date string) (dataframe.DataFrame, error)
```

StockGdfxHoldingDetailEm 东方财富-股东分析-持股明细 date: 日期 YYYYMMDD

[源码](../stock_feature/stock_gdfx_em.go)

<a id="stockgdfxholdingstatisticsem"></a>

## StockGdfxHoldingStatisticsEm

```go
func StockGdfxHoldingStatisticsEm(date string) ([]StockGdfxHoldingItem, error)
```

StockGdfxHoldingStatisticsEm 东方财富网-数据中心-股东分析-股东持股统计-十大股东 date: 报告期，格式 "20210930"

[源码](../stock_feature/stock_feature_gdfx_em.go)

<a id="stockggcgem"></a>

## StockGgcgEm

```go
func StockGgcgEm(symbol string) (dataframe.DataFrame, error)
```

StockGgcgEm 东方财富网-数据中心-特色数据-高管持股 symbol: "全部", "股东增持", "股东减持"

[源码](../stock_feature/stock_gdzjc_em.go)

<a id="stockgpzydetailem"></a>

## StockGpzyDetailEm

```go
func StockGpzyDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockGpzyDetailEm 东方财富-股权质押详情

[源码](../stock_feature/stock_gpzy_em.go)

<a id="stockgpzyem"></a>

## StockGpzyEm

```go
func StockGpzyEm() (dataframe.DataFrame, error)
```

StockGpzyEm 东方财富-股权质押

[源码](../stock_feature/stock_gpzy_em.go)

<a id="stockgpzypledgeratioem"></a>

## StockGpzyPledgeRatioEm

```go
func StockGpzyPledgeRatioEm(date string) ([]StockGpzyPledgeRatioItem, error)
```

StockGpzyPledgeRatioEm 东方财富网-数据中心-特色数据-股权质押-上市公司质押比例 date: 指定交易日，格式 "20240906"

[源码](../stock_feature/stock_feature_gpzy_em.go)

<a id="stockgpzyprofileem"></a>

## StockGpzyProfileEm

```go
func StockGpzyProfileEm() ([]StockGpzyProfileItem, error)
```

StockGpzyProfileEm 东方财富网-数据中心-特色数据-股权质押-股权质押市场概况

[源码](../stock_feature/stock_feature_gpzy_em.go)

<a id="stockhistem"></a>

## StockHistEm

```go
func StockHistEm(symbol, period, adjust string, startDate, endDate string) (dataframe.DataFrame, error)
```

StockHistEm 东方财富-历史行情

[源码](../stock_feature/stock_hist_em.go)

<a id="stockhkggtcomponentsem"></a>

## StockHkGgtComponentsEm

```go
func StockHkGgtComponentsEm() ([]StockSpotItem, error)
```

StockHkGgtComponentsEm 东方财富网-行情中心-港股市场-港股通成份股

[源码](../stock_feature/stock_feature_hsgt_em.go)

<a id="stockhkindicatoreniu"></a>

## StockHkIndicatorEniu

```go
func StockHkIndicatorEniu(symbol, indicator string) ([]map[string]interface{}, error)
```

StockHkIndicatorEniu 亿牛网-港股指标 symbol: 港股代码，如 "hk01093" indicator: 指标类型，可选 "港股", "市盈率", "市净率", "股息率", "ROE", "市值"

[源码](../stock_feature/stock_feature_indicator.go)

<a id="stockhkvaluationbaidu"></a>

## StockHkValuationBaidu

```go
func StockHkValuationBaidu(symbol, indicator, period string) (dataframe.DataFrame, error)
```

StockHkValuationBaidu 百度股市通-港股估值 symbol: 股票代码 indicator: 指标 "总市值", "市盈率", "市净率", "市销率" period: 周期 "全部", "近1年", "近3年", "近5年", "近10年"

[源码](../stock_feature/stock_hk_valuation_baidu.go)

<a id="stockhotdealxq"></a>

## StockHotDealXq

```go
func StockHotDealXq(symbol string) (dataframe.DataFrame, error)
```

StockHotDealXq 雪球-交易热度 symbol: 类型 "沪深", "港股", "美股"

[源码](../stock_feature/stock_hot_xq.go)

<a id="stockhotfollowxq"></a>

## StockHotFollowXq

```go
func StockHotFollowXq(symbol string) (dataframe.DataFrame, error)
```

StockHotFollowXq 雪球-关注人数 symbol: 类型 "沪深", "港股", "美股"

[源码](../stock_feature/stock_hot_xq.go)

<a id="stockhottweetxq"></a>

## StockHotTweetXq

```go
func StockHotTweetXq(symbol string) (dataframe.DataFrame, error)
```

StockHotTweetXq 雪球-讨论数 symbol: 类型 "沪深", "港股", "美股"

[源码](../stock_feature/stock_hot_xq.go)

<a id="stockhotxq"></a>

## StockHotXq

```go
func StockHotXq() (dataframe.DataFrame, error)
```

StockHotXq 雪球-热门股票

[源码](../stock_feature/stock_inner_trade_xq.go)

<a id="stockhsgtemflow"></a>

## StockHsgtEmFlow

```go
func StockHsgtEmFlow(indicator string) (dataframe.DataFrame, error)
```

StockHsgtEmFlow 东方财富-沪深港通资金流向

[源码](../stock_feature/stock_hsgt_em.go)

<a id="stockhsgtexchangerate"></a>

## StockHsgtExchangeRate

```go
func StockHsgtExchangeRate() (dataframe.DataFrame, error)
```

StockHsgtExchangeRate 港股通汇率

[源码](../stock_feature/stock_hsgt_em.go)

<a id="stockhsgtfundflowsummaryem"></a>

## StockHsgtFundFlowSummaryEm

```go
func StockHsgtFundFlowSummaryEm() ([]StockHsgtFundFlowItem, error)
```

StockHsgtFundFlowSummaryEm 东方财富网-数据中心-资金流向-沪深港通资金流向

[源码](../stock_feature/stock_feature_hsgt_em.go)

<a id="stockhsgtfundminem"></a>

## StockHsgtFundMinEm

```go
func StockHsgtFundMinEm(symbol string) (dataframe.DataFrame, error)
```

StockHsgtFundMinEm 东方财富-沪深港通资金流向-分钟数据 symbol: 类型 "北向资金", "南向资金"

[源码](../stock_feature/stock_hsgt_min_em.go)

<a id="stockhsgtholdstockem"></a>

## StockHsgtHoldStockEm

```go
func StockHsgtHoldStockEm(market, indicator string) ([]StockHsgtHoldItem, error)
```

StockHsgtHoldStockEm 东方财富-数据中心-沪深港通持股-个股排行 market: 市场类型，可选 "北向", "沪股通", "深股通" indicator: 排行周期，可选 "今日排行", "3日排行", "5日排行", "10日排行", "月排行", "季排行", "年排行"

[源码](../stock_feature/stock_feature_hsgt_em.go)

<a id="stockhsgtminem"></a>

## StockHsgtMinEm

```go
func StockHsgtMinEm() (dataframe.DataFrame, error)
```

StockHsgtMinEm 东方财富-沪深港通分时资金流向

[源码](../stock_feature/stock_hsgt_em.go)

<a id="stockhsgtspotem"></a>

## StockHsgtSpotEm

```go
func StockHsgtSpotEm() ([]StockSpotItem, error)
```

StockHsgtSpotEm 东方财富网-沪深港通持股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockinfochange"></a>

## StockInfoChange

```go
func StockInfoChange() (dataframe.DataFrame, error)
```

StockInfoChange 股票信息变更

[源码](../stock_feature/stock_account_em.go)

<a id="stockinfocjzcem"></a>

## StockInfoCjzcEm

```go
func StockInfoCjzcEm() (dataframe.DataFrame, error)
```

StockInfoCjzcEm 东方财富-财经早餐

[源码](../stock_feature/stock_info.go)

<a id="stockinfoglobalcls"></a>

## StockInfoGlobalCls

```go
func StockInfoGlobalCls(symbol string) (dataframe.DataFrame, error)
```

StockInfoGlobalCls 财联社-全球财经快讯 symbol: 类型 "全部", "重点", "A股"

[源码](../stock_feature/stock_info.go)

<a id="stockinfoglobalem"></a>

## StockInfoGlobalEm

```go
func StockInfoGlobalEm() (dataframe.DataFrame, error)
```

StockInfoGlobalEm 东方财富-全球财经快讯

[源码](../stock_feature/stock_info.go)

<a id="stockinfoglobalfutu"></a>

## StockInfoGlobalFutu

```go
func StockInfoGlobalFutu() (dataframe.DataFrame, error)
```

StockInfoGlobalFutu 富途牛牛-全球财经快讯

[源码](../stock_feature/stock_info.go)

<a id="stockinfoglobalsina"></a>

## StockInfoGlobalSina

```go
func StockInfoGlobalSina() (dataframe.DataFrame, error)
```

StockInfoGlobalSina 新浪财经-全球财经快讯

[源码](../stock_feature/stock_info.go)

<a id="stockinfoglobalths"></a>

## StockInfoGlobalThs

```go
func StockInfoGlobalThs() (dataframe.DataFrame, error)
```

StockInfoGlobalThs 同花顺-全球财经快讯

[源码](../stock_feature/stock_info.go)

<a id="stockinnertradexq"></a>

## StockInnerTradeXq

```go
func StockInnerTradeXq(symbol string) (dataframe.DataFrame, error)
```

StockInnerTradeXq 雪球-内部交易

[源码](../stock_feature/stock_inner_trade_xq.go)

<a id="stockirmcninfo"></a>

## StockIrmCninfo

```go
func StockIrmCninfo(symbol string) (dataframe.DataFrame, error)
```

StockIrmCninfo 巨潮资讯-互动易

[源码](../stock_feature/stock_disclosure_cninfo.go)

<a id="stockjgdydetailem"></a>

## StockJgdyDetailEm

```go
func StockJgdyDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockJgdyDetailEm 东方财富-机构调研详情

[源码](../stock_feature/stock_jgdy_em.go)

<a id="stockjgdyem"></a>

## StockJgdyEm

```go
func StockJgdyEm(date string) (dataframe.DataFrame, error)
```

StockJgdyEm 东方财富-机构调研

[源码](../stock_feature/stock_jgdy_em.go)

<a id="stockkcbaspotem"></a>

## StockKcbASpotEm

```go
func StockKcbASpotEm() ([]StockSpotItem, error)
```

StockKcbASpotEm 东方财富网-科创板-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stocklhyybcapital"></a>

## StockLhYybCapital

```go
func StockLhYybCapital() (dataframe.DataFrame, error)
```

StockLhYybCapital 龙虎榜-营业部资金排名

[源码](../stock_feature/stock_lh_yybpm.go)

<a id="stocklhyybcontrol"></a>

## StockLhYybControl

```go
func StockLhYybControl() (dataframe.DataFrame, error)
```

StockLhYybControl 龙虎榜-营业部统计

[源码](../stock_feature/stock_lh_yybpm.go)

<a id="stocklhyybmost"></a>

## StockLhYybMost

```go
func StockLhYybMost() (dataframe.DataFrame, error)
```

StockLhYybMost 龙虎榜-营业部上榜次数

[源码](../stock_feature/stock_lh_yybpm.go)

<a id="stocklhbdetailem"></a>

## StockLhbDetailEm

```go
func StockLhbDetailEm(startDate, endDate string) ([]StockLhbDetailItem, error)
```

StockLhbDetailEm 东方财富网-数据中心-龙虎榜单-龙虎榜详情 startDate, endDate: 日期范围，格式 "20230403"

[源码](../stock_feature/stock_feature_lhb_em.go)

<a id="stocklhbggtjsina"></a>

## StockLhbGgtjSina

```go
func StockLhbGgtjSina(symbol string) (dataframe.DataFrame, error)
```

StockLhbGgtjSina 新浪-龙虎榜-个股统计 symbol: 统计天数，5/10/30/60

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbjgmmtjem"></a>

## StockLhbJgmmtjEm

```go
func StockLhbJgmmtjEm(startDate, endDate string) (dataframe.DataFrame, error)
```

StockLhbJgmmtjEm 东方财富-龙虎榜-机构买卖统计 startDate: 开始日期 endDate: 结束日期

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbjgstatisticem"></a>

## StockLhbJgstatisticEm

```go
func StockLhbJgstatisticEm(symbol string) (dataframe.DataFrame, error)
```

StockLhbJgstatisticEm 东方财富-龙虎榜-机构席位统计 symbol: 统计周期，近一月/近三月/近六月/近一年

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbstockdetailem"></a>

## StockLhbStockDetailEm

```go
func StockLhbStockDetailEm(symbol, startDate, endDate string) (dataframe.DataFrame, error)
```

StockLhbStockDetailEm 东方财富-龙虎榜-个股龙虎榜详情 symbol: 股票代码 startDate: 开始日期 endDate: 结束日期

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbstockstatisticem"></a>

## StockLhbStockStatisticEm

```go
func StockLhbStockStatisticEm(symbol string) ([]StockLhbStatisticItem, error)
```

StockLhbStockStatisticEm 东方财富网-数据中心-龙虎榜单-个股上榜统计 symbol: 时间范围，可选 "近一月", "近三月", "近六月", "近一年"

[源码](../stock_feature/stock_feature_lhb_em.go)

<a id="stocklhbtraderstatisticem"></a>

## StockLhbTraderstatisticEm

```go
func StockLhbTraderstatisticEm(symbol string) (dataframe.DataFrame, error)
```

StockLhbTraderstatisticEm 东方财富-龙虎榜-营业部统计 symbol: 统计周期

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbyybdetailem"></a>

## StockLhbYybDetailEm

```go
func StockLhbYybDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockLhbYybDetailEm 东方财富-龙虎榜-营业部详情 symbol: 营业部代码

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stocklhbyybphem"></a>

## StockLhbYybphEm

```go
func StockLhbYybphEm(symbol string) (dataframe.DataFrame, error)
```

StockLhbYybphEm 东方财富-龙虎榜-营业部排行 symbol: 统计周期

[源码](../stock_feature/stock_lhb_full_em.go)

<a id="stockmarginaccountinfo"></a>

## StockMarginAccountInfo

```go
func StockMarginAccountInfo() ([]StockMarginAccountInfoItem, error)
```

StockMarginAccountInfo 东方财富网-数据中心-融资融券-融资融券账户统计-两融账户信息

[源码](../stock_feature/stock_feature_margin_em.go)

<a id="stockmarginem"></a>

## StockMarginEm

```go
func StockMarginEm(startDate, endDate string) (dataframe.DataFrame, error)
```

StockMarginEm 东方财富-融资融券数据

[源码](../stock_feature/stock_margin_em.go)

<a id="stockmarginsse"></a>

## StockMarginSse

```go
func StockMarginSse(date string) (dataframe.DataFrame, error)
```

StockMarginSse 上交所融资融券汇总

[源码](../stock_feature/stock_margin_em.go)

<a id="stockmarginszse"></a>

## StockMarginSzse

```go
func StockMarginSzse(date string) (dataframe.DataFrame, error)
```

StockMarginSzse 深交所融资融券汇总

[源码](../stock_feature/stock_margin_em.go)

<a id="stockmarketactivitylegu"></a>

## StockMarketActivityLegu

```go
func StockMarketActivityLegu() (dataframe.DataFrame, error)
```

StockMarketActivityLegu 乐估乐股-市场活跃度

[源码](../stock_feature/stock_market_legu.go)

<a id="stocknewspotem"></a>

## StockNewSpotEm

```go
func StockNewSpotEm() ([]StockSpotItem, error)
```

StockNewSpotEm 东方财富网-新股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockpankouem"></a>

## StockPankouEm

```go
func StockPankouEm() (dataframe.DataFrame, error)
```

StockPankouEm 东方财富-盘口异动

[源码](../stock_feature/stock_pankou_em.go)

<a id="stockpgem"></a>

## StockPgEm

```go
func StockPgEm() (dataframe.DataFrame, error)
```

StockPgEm 东方财富-配股

[源码](../stock_feature/stock_zf_pg.go)

<a id="stockqbzfem"></a>

## StockQbzfEm

```go
func StockQbzfEm() (dataframe.DataFrame, error)
```

StockQbzfEm 东方财富-全部增发

[源码](../stock_feature/stock_zf_pg.go)

<a id="stockqsjyem"></a>

## StockQsjyEm

```go
func StockQsjyEm(date string) (dataframe.DataFrame, error)
```

StockQsjyEm 东方财富-强势股统计

[源码](../stock_feature/stock_pankou_em.go)

<a id="stockrankcxdths"></a>

## StockRankCxdThs

```go
func StockRankCxdThs(symbol string) (dataframe.DataFrame, error)
```

StockRankCxdThs 同花顺-技术选股-创新低 symbol: 类型 "创月新低", "创季新低", "创半年新低", "创年新低", "创历史新低"

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankcxflths"></a>

## StockRankCxflThs

```go
func StockRankCxflThs() (dataframe.DataFrame, error)
```

StockRankCxflThs 同花顺-技术选股-持续放量

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankcxgths"></a>

## StockRankCxgThs

```go
func StockRankCxgThs(symbol string) (dataframe.DataFrame, error)
```

StockRankCxgThs 同花顺-技术选股-创新高 symbol: 类型 "创月新高", "创季新高", "创半年新高", "创年新高", "创历史新高"

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankcxslths"></a>

## StockRankCxslThs

```go
func StockRankCxslThs() (dataframe.DataFrame, error)
```

StockRankCxslThs 同花顺-技术选股-持续缩量

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankljqdths"></a>

## StockRankLjqdThs

```go
func StockRankLjqdThs() (dataframe.DataFrame, error)
```

StockRankLjqdThs 同花顺-技术选股-量价齐跌

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankljqsths"></a>

## StockRankLjqsThs

```go
func StockRankLjqsThs() (dataframe.DataFrame, error)
```

StockRankLjqsThs 同花顺-技术选股-量价齐升

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockranklxszths"></a>

## StockRankLxszThs

```go
func StockRankLxszThs() (dataframe.DataFrame, error)
```

StockRankLxszThs 同花顺-技术选股-连续上涨

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockranklxxdths"></a>

## StockRankLxxdThs

```go
func StockRankLxxdThs() (dataframe.DataFrame, error)
```

StockRankLxxdThs 同花顺-技术选股-连续下跌

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankxstpths"></a>

## StockRankXstpThs

```go
func StockRankXstpThs(symbol string) (dataframe.DataFrame, error)
```

StockRankXstpThs 同花顺-技术选股-向上突破 symbol: 均线类型 "5日均线", "10日均线", "20日均线", "30日均线", "60日均线", "90日均线", "250日均线", "500日均线"

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankxxtpths"></a>

## StockRankXxtpThs

```go
func StockRankXxtpThs(symbol string) (dataframe.DataFrame, error)
```

StockRankXxtpThs 同花顺-技术选股-向下突破 symbol: 均线类型

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockrankxzjpths"></a>

## StockRankXzjpThs

```go
func StockRankXzjpThs() (dataframe.DataFrame, error)
```

StockRankXzjpThs 同花顺-技术选股-险资举牌

[源码](../stock_feature/stock_technology_ths.go)

<a id="stockreportdisclosure"></a>

## StockReportDisclosure

```go
func StockReportDisclosure(symbol, market string) (dataframe.DataFrame, error)
```

StockReportDisclosure 巨潮资讯-业绩预告披露时间 symbol: 报告期 如 "2023年报" market: 市场 "沪市主板", "深市主板", "创业板", "科创板", "北交所"

[源码](../stock_feature/stock_yjyg_cninfo.go)

<a id="stockreportem"></a>

## StockReportEm

```go
func StockReportEm(symbol string) (dataframe.DataFrame, error)
```

StockReportEm 东方财富-研究报告

[源码](../stock_feature/stock_report_em.go)

<a id="stockresearchreportem"></a>

## StockResearchReportEm

```go
func StockResearchReportEm(symbol string) (dataframe.DataFrame, error)
```

StockResearchReportEm 东方财富-研究报告详情

[源码](../stock_feature/stock_report_em.go)

<a id="stocksgtreferenceexchangeratesse"></a>

## StockSgtReferenceExchangeRateSse

```go
func StockSgtReferenceExchangeRateSse() (dataframe.DataFrame, error)
```

StockSgtReferenceExchangeRateSse 上交所-港股通参考汇率

[源码](../stock_feature/stock_hsgt_exchange_rate.go)

<a id="stocksgtreferenceexchangerateszse"></a>

## StockSgtReferenceExchangeRateSzse

```go
func StockSgtReferenceExchangeRateSzse() (dataframe.DataFrame, error)
```

StockSgtReferenceExchangeRateSzse 深交所-港股通参考汇率

[源码](../stock_feature/stock_hsgt_exchange_rate.go)

<a id="stocksgtsettlementexchangeratesse"></a>

## StockSgtSettlementExchangeRateSse

```go
func StockSgtSettlementExchangeRateSse() (dataframe.DataFrame, error)
```

StockSgtSettlementExchangeRateSse 上交所-港股通结算汇率

[源码](../stock_feature/stock_hsgt_exchange_rate.go)

<a id="stocksgtsettlementexchangerateszse"></a>

## StockSgtSettlementExchangeRateSzse

```go
func StockSgtSettlementExchangeRateSzse() (dataframe.DataFrame, error)
```

StockSgtSettlementExchangeRateSzse 深交所-港股通结算汇率

[源码](../stock_feature/stock_hsgt_exchange_rate.go)

<a id="stockshaspotem"></a>

## StockShASpotEm

```go
func StockShASpotEm() ([]StockSpotItem, error)
```

StockShASpotEm 东方财富网-沪 A 股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stocksnssseinfo"></a>

## StockSnsSseinfo

```go
func StockSnsSseinfo(symbol string) (dataframe.DataFrame, error)
```

StockSnsSseinfo 上证e互动 symbol: 股票代码

[源码](../stock_feature/stock_sns_sseinfo.go)

<a id="stocksyem"></a>

## StockSyEm

```go
func StockSyEm() (dataframe.DataFrame, error)
```

StockSyEm 东方财富-数据中心-商誉

[源码](../stock_feature/stock_sy_em.go)

<a id="stockszaspotem"></a>

## StockSzASpotEm

```go
func StockSzASpotEm() ([]StockSpotItem, error)
```

StockSzASpotEm 东方财富网-深 A 股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stocktfpem"></a>

## StockTfpEm

```go
func StockTfpEm(date string) ([]StockTfpItem, error)
```

StockTfpEm 东方财富网-数据中心-特色数据-停复牌信息 date: 查询日期，格式 "20240426"

[源码](../stock_feature/stock_feature_tfp_em.go)

<a id="stockthreereportem"></a>

## StockThreeReportEm

```go
func StockThreeReportEm(symbol, reportType string) (dataframe.DataFrame, error)
```

StockThreeReportEm 东方财富-三大报表

[源码](../stock_feature/stock_three_report_em.go)

<a id="stockusvaluationbaidu"></a>

## StockUsValuationBaidu

```go
func StockUsValuationBaidu(symbol, indicator, period string) (dataframe.DataFrame, error)
```

StockUsValuationBaidu 百度股市通-美股估值 symbol: 股票代码 indicator: 指标 "总市值", "市盈率", "市净率", "市销率" period: 周期 "全部", "近1年", "近3年", "近5年", "近10年"

[源码](../stock_feature/stock_us_valuation_baidu.go)

<a id="stockvalueem"></a>

## StockValueEm

```go
func StockValueEm(symbol string) ([]StockValueItem, error)
```

StockValueEm 东方财富网-数据中心-估值分析 symbol: 股票代码

[源码](../stock_feature/stock_feature_value_em.go)

<a id="stockyjbbem"></a>

## StockYjbbEm

```go
func StockYjbbEm(date string) ([]StockYjbbItem, error)
```

StockYjbbEm 东方财富-数据中心-年报季报-业绩快报-业绩报表 date: 报告期，如 "20200331", "20200630", "20200930", "20201231"

[源码](../stock_feature/stock_feature_yjbb_em.go)

<a id="stockyjkbem"></a>

## StockYjkbEm

```go
func StockYjkbEm(date string) (dataframe.DataFrame, error)
```

StockYjkbEm 东方财富-业绩快报 date: 报告期，如 20231231

[源码](../stock_feature/stock_yjyg_em.go)

<a id="stockyjygem"></a>

## StockYjygEm

```go
func StockYjygEm(date string) (dataframe.DataFrame, error)
```

StockYjygEm 东方财富-业绩预告 date: 报告期，如 20231231

[源码](../stock_feature/stock_yjyg_em.go)

<a id="stockyzxdrem"></a>

## StockYzxdrEm

```go
func StockYzxdrEm(symbol string) (dataframe.DataFrame, error)
```

StockYzxdrEm 东方财富-数据中心-一致性预期-盈利预测 symbol: 股票代码

[源码](../stock_feature/stock_yzxdr_em.go)

<a id="stockzbpoolem"></a>

## StockZbPoolEm

```go
func StockZbPoolEm(date string) ([]map[string]interface{}, error)
```

StockZbPoolEm 东方财富网-行情中心-涨停板行情-炸板股池 date: 交易日，格式 "20240415"

[源码](../stock_feature/stock_feature_ztb_em.go)

<a id="stockzdhtmxem"></a>

## StockZdhtmxEm

```go
func StockZdhtmxEm() (dataframe.DataFrame, error)
```

StockZdhtmxEm 东方财富-数据中心-重大合同明细

[源码](../stock_feature/stock_zdhtmx_em.go)

<a id="stockzhagdhs"></a>

## StockZhAGdhs

```go
func StockZhAGdhs(symbol string) (dataframe.DataFrame, error)
```

StockZhAGdhs A股股东户数 symbol: 股票代码

[源码](../stock_feature/stock_gdhs.go)

<a id="stockzhagdhsdetailem"></a>

## StockZhAGdhsDetailEm

```go
func StockZhAGdhsDetailEm(symbol string) (dataframe.DataFrame, error)
```

StockZhAGdhsDetailEm 东方财富-股东户数详情 symbol: 股票代码

[源码](../stock_feature/stock_gdhs.go)

<a id="stockzhahisttx"></a>

## StockZhAHistTx

```go
func StockZhAHistTx(symbol, startDate, endDate, adjust string) (dataframe.DataFrame, error)
```

StockZhAHistTx 腾讯财经 A 股日线。日期可用 YYYYMMDD 或 YYYY-MM-DD。 adjust 接受 ""（不复权）、"qfq" 和 "hfq"；成交量统一为股。

[源码](../stock_feature/stock_hist_tx.go)

<a id="stockzhaspotem"></a>

## StockZhASpotEm

```go
func StockZhASpotEm() ([]StockSpotItem, error)
```

StockZhASpotEm 东方财富网-沪深京 A 股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockzhbspotem"></a>

## StockZhBSpotEm

```go
func StockZhBSpotEm() ([]StockSpotItem, error)
```

StockZhBSpotEm 东方财富网-沪深 B 股-实时行情

[源码](../stock_feature/stock_feature_hist_em.go)

<a id="stockzhvaluationbaidu"></a>

## StockZhValuationBaidu

```go
func StockZhValuationBaidu(symbol, indicator, period string) (dataframe.DataFrame, error)
```

StockZhValuationBaidu 百度股市通-A股估值 symbol: 股票代码 indicator: 指标 "总市值", "市盈率", "市净率", "市销率" period: 周期 "全部", "近1年", "近3年", "近5年", "近10年"

[源码](../stock_feature/stock_zh_valuation_baidu.go)

<a id="stockzhvotebaidu"></a>

## StockZhVoteBaidu

```go
func StockZhVoteBaidu(symbol string) (dataframe.DataFrame, error)
```

StockZhVoteBaidu 百度股市通-A股投票 symbol: 股票代码

[源码](../stock_feature/stock_zh_vote_baidu.go)

<a id="stockztpoolem"></a>

## StockZtPoolEm

```go
func StockZtPoolEm(date string) ([]StockZtPoolItem, error)
```

StockZtPoolEm 东方财富网-行情中心-涨停板行情-涨停股池 date: 交易日，格式 "20241008"

[源码](../stock_feature/stock_feature_ztb_em.go)

<a id="stockztpoolpreviousem"></a>

## StockZtPoolPreviousEm

```go
func StockZtPoolPreviousEm(date string) ([]StockZtPoolPreviousItem, error)
```

StockZtPoolPreviousEm 东方财富网-行情中心-涨停板行情-昨日涨停股池 date: 交易日，格式 "20240415"

[源码](../stock_feature/stock_feature_ztb_em.go)
