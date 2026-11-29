<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# fund

[API 索引](README.md) · [Go 源码](../fund) · [维护说明](maintenance.md)

## 目录

- [`AmacAicInfo`](#amacaicinfo)
- [`AmacFundAccount`](#amacfundaccount)
- [`AmacFundAccountSubFund`](#amacfundaccountsubfund)
- [`AmacFundInfo`](#amacfundinfo)
- [`AmacFundSub`](#amacfundsub)
- [`AmacFuturesInfo`](#amacfuturesinfo)
- [`AmacManagerClassifyInfo`](#amacmanagerclassifyinfo)
- [`AmacManagerInfo`](#amacmanagerinfo)
- [`AmacManagerSecuritiesInfo`](#amacmanagersecuritiesinfo)
- [`AmacMemberInfo`](#amacmemberinfo)
- [`AmacMemberRosterInfo`](#amacmemberrosterinfo)
- [`AmacMemberSubInfo`](#amacmembersubinfo)
- [`AmacPersonFund`](#amacpersonfund)
- [`AmacPersonFundOrg`](#amacpersonfundorg)
- [`AmacSecuritiesInfo`](#amacsecuritiesinfo)
- [`FundAnnouncementDividendEm`](#fundannouncementdividendem)
- [`FundAnnouncementPersonnelEm`](#fundannouncementpersonnelem)
- [`FundAnnouncementReportEm`](#fundannouncementreportem)
- [`FundAumEm`](#fundaumem)
- [`FundAumHistEm`](#fundaumhistem)
- [`FundAumTrendEm`](#fundaumtrendem)
- [`FundBalancePositionLg`](#fundbalancepositionlg)
- [`FundCfEm`](#fundcfem)
- [`FundEtfCategorySina`](#fundetfcategorysina)
- [`FundEtfDividendSina`](#fundetfdividendsina)
- [`FundEtfFundDailyEm`](#fundetffunddailyem)
- [`FundEtfFundInfoEm`](#fundetffundinfoem)
- [`FundEtfHistEm`](#fundetfhistem)
- [`FundEtfHistMinEm`](#fundetfhistminem)
- [`FundEtfHistSina`](#fundetfhistsina)
- [`FundEtfSpotEm`](#fundetfspotem)
- [`FundEtfSpotThs`](#fundetfspotths)
- [`FundExchangeRankEm`](#fundexchangerankem)
- [`FundFeeEm`](#fundfeeem)
- [`FundFhEm`](#fundfhem)
- [`FundFhRankEm`](#fundfhrankem)
- [`FundFinancialFundDailyEm`](#fundfinancialfunddailyem)
- [`FundFinancialFundInfoEm`](#fundfinancialfundinfoem)
- [`FundGradedFundDailyEm`](#fundgradedfunddailyem)
- [`FundGradedFundInfoEm`](#fundgradedfundinfoem)
- [`FundHistXq`](#fundhistxq)
- [`FundHkFundHistEm`](#fundhkfundhistem)
- [`FundHkRankEm`](#fundhkrankem)
- [`FundHoldStructureEm`](#fundholdstructureem)
- [`FundHqTimeEm`](#fundhqtimeem)
- [`FundIndividualDetailInfoEm`](#fundindividualdetailinfoem)
- [`FundInfoIndexEm`](#fundinfoindexem)
- [`FundInfoXq`](#fundinfoxq)
- [`FundLcxRankEm`](#fundlcxrankem)
- [`FundLinghuoPositionLg`](#fundlinghuopositionlg)
- [`FundLofHistEm`](#fundlofhistem)
- [`FundLofHistMinEm`](#fundlofhistminem)
- [`FundLofSpotEm`](#fundlofspotem)
- [`FundManagerEm`](#fundmanagerem)
- [`FundMarketXq`](#fundmarketxq)
- [`FundMoneyFundDailyEm`](#fundmoneyfunddailyem)
- [`FundMoneyFundInfoEm`](#fundmoneyfundinfoem)
- [`FundMoneyRankEm`](#fundmoneyrankem)
- [`FundNameEm`](#fundnameem)
- [`FundNetValueXq`](#fundnetvaluexq)
- [`FundNewFoundEm`](#fundnewfoundem)
- [`FundOpenFundDailyEm`](#fundopenfunddailyem)
- [`FundOpenFundInfoEm`](#fundopenfundinfoem)
- [`FundOpenFundRankEm`](#fundopenfundrankem)
- [`FundOverviewEm`](#fundoverviewem)
- [`FundPortfolioBondHoldEm`](#fundportfoliobondholdem)
- [`FundPortfolioChangeEm`](#fundportfoliochangeem)
- [`FundPortfolioHoldEm`](#fundportfolioholdem)
- [`FundPortfolioIndustryAllocationEm`](#fundportfolioindustryallocationem)
- [`FundPortfolioXq`](#fundportfolioxq)
- [`FundPurchaseEm`](#fundpurchaseem)
- [`FundRatingAll`](#fundratingall)
- [`FundRatingJa`](#fundratingja)
- [`FundRatingSh`](#fundratingsh)
- [`FundRatingZs`](#fundratingzs)
- [`FundReportAssetAllocationCninfo`](#fundreportassetallocationcninfo)
- [`FundReportCombineCninfo`](#fundreportcombinecninfo)
- [`FundReportIndustryAllocationCninfo`](#fundreportindustryallocationcninfo)
- [`FundReportStockCninfo`](#fundreportstockcninfo)
- [`FundScaleChangeEm`](#fundscalechangeem)
- [`FundScaleCloseSina`](#fundscaleclosesina)
- [`FundScaleOpenSina`](#fundscaleopensina)
- [`FundScaleStructuredSina`](#fundscalestructuredsina)
- [`FundSearchXq`](#fundsearchxq)
- [`FundStockPositionLg`](#fundstockpositionlg)
- [`FundValueEstimationEm`](#fundvalueestimationem)

<a id="amacaicinfo"></a>

## AmacAicInfo

```go
func AmacAicInfo() ([]map[string]interface{}, error)
```

AmacAicInfo 获取中国证券投资基金业协会-信息公示-基金产品-证券公司直投基金 [https://gs.amac.org.cn/amac-infodisc/res/aoin/product/index.html](https://gs.amac.org.cn/amac-infodisc/res/aoin/product/index.html)

[源码](../fund/fund_amac.go)

<a id="amacfundaccount"></a>

## AmacFundAccount

```go
func AmacFundAccount() ([]map[string]interface{}, error)
```

AmacFundAccount 获取中国证券投资基金业协会-信息公示-基金产品-基金公司及子公司集合资管产品公示 [https://gs.amac.org.cn/amac-infodisc/res/fund/account/index.html](https://gs.amac.org.cn/amac-infodisc/res/fund/account/index.html)

[源码](../fund/fund_amac.go)

<a id="amacfundaccountsubfund"></a>

## AmacFundAccountSubFund

```go
func AmacFundAccountSubFund() ([]map[string]interface{}, error)
```

AmacFundAccountSubFund 获取中国证券投资基金业协会-信息公示-基金产品-资产支持专项计划 [https://gs.amac.org.cn/amac-infodisc/res/fund/abs/index.html](https://gs.amac.org.cn/amac-infodisc/res/fund/abs/index.html)

[源码](../fund/fund_amac.go)

<a id="amacfundinfo"></a>

## AmacFundInfo

```go
func AmacFundInfo(startPage, endPage string) ([]map[string]interface{}, error)
```

AmacFundInfo 获取中国证券投资基金业协会-信息公示-基金产品-私募基金管理人基金产品 [https://gs.amac.org.cn/amac-infodisc/res/pof/fund/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/fund/index.html)

[源码](../fund/fund_amac.go)

<a id="amacfundsub"></a>

## AmacFundSub

```go
func AmacFundSub() ([]map[string]interface{}, error)
```

AmacFundSub 获取中国证券投资基金业协会-信息公示-基金产品-证券公司私募投资基金 [https://gs.amac.org.cn/amac-infodisc/res/pof/subfund/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/subfund/index.html)

[源码](../fund/fund_amac.go)

<a id="amacfuturesinfo"></a>

## AmacFuturesInfo

```go
func AmacFuturesInfo() ([]map[string]interface{}, error)
```

AmacFuturesInfo 获取中国证券投资基金业协会-信息公示-基金产品-期货公司集合资管产品公示 [https://gs.amac.org.cn/amac-infodisc/res/pof/futures/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/futures/index.html)

[源码](../fund/fund_amac.go)

<a id="amacmanagerclassifyinfo"></a>

## AmacManagerClassifyInfo

```go
func AmacManagerClassifyInfo() ([]map[string]interface{}, error)
```

AmacManagerClassifyInfo 获取中国证券投资基金业协会-信息公示-私募基金管理人公示-私募基金管理人分类公示 [https://gs.amac.org.cn/amac-infodisc/res/pof/manager/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/manager/index.html)

[源码](../fund/fund_amac.go)

<a id="amacmanagerinfo"></a>

## AmacManagerInfo

```go
func AmacManagerInfo() ([]map[string]interface{}, error)
```

AmacManagerInfo 获取中国证券投资基金业协会-信息公示-私募基金管理人公示-私募基金管理人综合查询 [https://gs.amac.org.cn/amac-infodisc/res/pof/manager/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/manager/index.html)

[源码](../fund/fund_amac.go)

<a id="amacmanagersecuritiesinfo"></a>

## AmacManagerSecuritiesInfo

```go
func AmacManagerSecuritiesInfo() ([]map[string]interface{}, error)
```

AmacManagerSecuritiesInfo 获取中国证券投资基金业协会-信息公示-诚信信息-已注销私募基金管理人名单 [https://gs.amac.org.cn/amac-infodisc/res/cancelled/manager/index.html](https://gs.amac.org.cn/amac-infodisc/res/cancelled/manager/index.html)

[源码](../fund/fund_amac.go)

<a id="amacmemberinfo"></a>

## AmacMemberInfo

```go
func AmacMemberInfo() ([]map[string]interface{}, error)
```

AmacMemberInfo 获取中国证券投资基金业协会-信息公示-会员信息-会员机构综合查询 [https://gs.amac.org.cn/amac-infodisc/res/pof/member/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/member/index.html)

[源码](../fund/fund_amac.go)

<a id="amacmemberrosterinfo"></a>

## AmacMemberRosterInfo

```go
func AmacMemberRosterInfo() ([]map[string]interface{}, error)
```

AmacMemberRosterInfo 此函数在Python源码中未找到对应实现

[源码](../fund/fund_amac.go)

<a id="amacmembersubinfo"></a>

## AmacMemberSubInfo

```go
func AmacMemberSubInfo() ([]map[string]interface{}, error)
```

AmacMemberSubInfo 获取中国证券投资基金业协会-信息公示-私募基金管理人公示-证券公司私募基金子公司管理人信息公示 [https://gs.amac.org.cn/amac-infodisc/res/pof/member/index.html?primaryInvestType=private](https://gs.amac.org.cn/amac-infodisc/res/pof/member/index.html?primaryInvestType=private)

[源码](../fund/fund_amac.go)

<a id="amacpersonfund"></a>

## AmacPersonFund

```go
func AmacPersonFund() ([]map[string]interface{}, error)
```

AmacPersonFund 获取中国证券投资基金业协会-信息公示-从业人员信息-债券投资交易相关人员公示 [https://gs.amac.org.cn/amac-infodisc/res/person/bond/index.html](https://gs.amac.org.cn/amac-infodisc/res/person/bond/index.html)

[源码](../fund/fund_amac.go)

<a id="amacpersonfundorg"></a>

## AmacPersonFundOrg

```go
func AmacPersonFundOrg(symbol string) ([]map[string]interface{}, error)
```

AmacPersonFundOrg 获取中国证券投资基金业协会-信息公示-从业人员信息-基金从业人员资格注册信息 [https://gs.amac.org.cn/amac-infodisc/res/person/fund/index.html](https://gs.amac.org.cn/amac-infodisc/res/person/fund/index.html)

[源码](../fund/fund_amac.go)

<a id="amacsecuritiesinfo"></a>

## AmacSecuritiesInfo

```go
func AmacSecuritiesInfo() ([]map[string]interface{}, error)
```

AmacSecuritiesInfo 获取中国证券投资基金业协会-信息公示-基金产品-证券公司集合资管产品公示 [https://gs.amac.org.cn/amac-infodisc/res/pof/securities/index.html](https://gs.amac.org.cn/amac-infodisc/res/pof/securities/index.html)

[源码](../fund/fund_amac.go)

<a id="fundannouncementdividendem"></a>

## FundAnnouncementDividendEm

```go
func FundAnnouncementDividendEm(symbol string) ([]map[string]interface{}, error)
```

FundAnnouncementDividendEm 获取基金分红配送公告 参数: symbol 基金代码，如 "000001"

[源码](../fund/fund_announcement_em.go)

<a id="fundannouncementpersonnelem"></a>

## FundAnnouncementPersonnelEm

```go
func FundAnnouncementPersonnelEm(symbol string) ([]map[string]interface{}, error)
```

FundAnnouncementPersonnelEm 获取基金人事调整公告 参数: symbol 基金代码，如 "000001"

[源码](../fund/fund_announcement_em.go)

<a id="fundannouncementreportem"></a>

## FundAnnouncementReportEm

```go
func FundAnnouncementReportEm(symbol string) ([]map[string]interface{}, error)
```

FundAnnouncementReportEm 获取基金定期报告公告 参数: symbol 基金代码，如 "000001"

[源码](../fund/fund_announcement_em.go)

<a id="fundaumem"></a>

## FundAumEm

```go
func FundAumEm() ([]map[string]interface{}, error)
```

FundAumEm 东方财富-基金-基金公司排名列表 [https://fund.eastmoney.com/Company/lsgm.html](https://fund.eastmoney.com/Company/lsgm.html) 返回: 基金公司排名列表

[源码](../fund/fund_aum_em.go)

<a id="fundaumhistem"></a>

## FundAumHistEm

```go
func FundAumHistEm(year string) ([]map[string]interface{}, error)
```

FundAumHistEm 东方财富-基金-基金公司历年管理规模排行列表 [https://fund.eastmoney.com/Company/lsgm.html](https://fund.eastmoney.com/Company/lsgm.html) 参数: year 年份，如 "2023" 返回: 基金公司历年管理规模排行列表

[源码](../fund/fund_aum_em.go)

<a id="fundaumtrendem"></a>

## FundAumTrendEm

```go
func FundAumTrendEm() ([]map[string]interface{}, error)
```

FundAumTrendEm 东方财富-基金-基金市场管理规模走势图 [https://fund.eastmoney.com/Company/default.html](https://fund.eastmoney.com/Company/default.html) 返回: 基金市场管理规模走势图

[源码](../fund/fund_aum_em.go)

<a id="fundbalancepositionlg"></a>

## FundBalancePositionLg

```go
func FundBalancePositionLg() ([]map[string]interface{}, error)
```

FundBalancePositionLg 获取乐咕乐股平衡混合型基金仓位数据 [https://legulegu.com/stockdata/fund-position/pos-pingheng](https://legulegu.com/stockdata/fund-position/pos-pingheng)

[源码](../fund/fund_position_lg.go)

<a id="fundcfem"></a>

## FundCfEm

```go
func FundCfEm(year string) ([]map[string]interface{}, error)
```

FundCfEm 获取天天基金网-基金数据-分红送配-基金拆分 [https://fund.eastmoney.com/data/fundchaifen.html](https://fund.eastmoney.com/data/fundchaifen.html)

[源码](../fund/fund_fhsp_em.go)

<a id="fundetfcategorysina"></a>

## FundEtfCategorySina

```go
func FundEtfCategorySina(symbol string) ([]map[string]interface{}, error)
```

FundEtfCategorySina 获取新浪财经基金列表 参数: symbol 基金类型 "LOF基金"、"ETF基金"等

[源码](../fund/fund_etf_sina.go)

<a id="fundetfdividendsina"></a>

## FundEtfDividendSina

```go
func FundEtfDividendSina(symbol string) ([]map[string]interface{}, error)
```

FundEtfDividendSina 获取ETF基金的累计分红信息 参数: symbol 基金代码，如 "sh510050"

[源码](../fund/fund_etf_sina.go)

<a id="fundetffunddailyem"></a>

## FundEtfFundDailyEm

```go
func FundEtfFundDailyEm() ([]map[string]interface{}, error)
```

FundEtfFundDailyEm 东方财富网-天天基金网-基金数据-场内交易基金 [https://fund.eastmoney.com/cnjy\_dwjz.html](https://fund.eastmoney.com/cnjy_dwjz.html) 返回: 当前交易日的所有场内交易基金数据

[源码](../fund/fund_em.go)

<a id="fundetffundinfoem"></a>

## FundEtfFundInfoEm

```go
func FundEtfFundInfoEm(symbol, startDate, endDate string) ([]map[string]interface{}, error)
```

FundEtfFundInfoEm 东方财富网-天天基金网-基金数据-场内交易基金-历史净值明细 [https://fundf10.eastmoney.com/jjjz\_511280.html](https://fundf10.eastmoney.com/jjjz_511280.html) 参数:

[源码](../fund/fund_em.go)

<a id="fundetfhistem"></a>

## FundEtfHistEm

```go
func FundEtfHistEm(symbol, period, startDate, endDate, adjust string) ([]map[string]interface{}, error)
```

FundEtfHistEm 获取 ETF 历史行情数据 [https://quote.eastmoney.com/concept/sz000062.html](https://quote.eastmoney.com/concept/sz000062.html) 参数:

[源码](../fund/fund_etf_em.go)

<a id="fundetfhistminem"></a>

## FundEtfHistMinEm

```go
func FundEtfHistMinEm(symbol, startDate, endDate, period, adjust string) ([]map[string]interface{}, error)
```

FundEtfHistMinEm 获取 ETF 分钟级别行情数据 参数:

[源码](../fund/fund_etf_em.go)

<a id="fundetfhistsina"></a>

## FundEtfHistSina

```go
func FundEtfHistSina(symbol string) ([]map[string]interface{}, error)
```

FundEtfHistSina 获取ETF基金的日行情数据 参数: symbol 基金代码，如 "sh510050"

[源码](../fund/fund_etf_sina.go)

<a id="fundetfspotem"></a>

## FundEtfSpotEm

```go
func FundEtfSpotEm() ([]map[string]interface{}, error)
```

FundEtfSpotEm 获取沪深京三大市场实时 ETF 行情数据 [https://quote.eastmoney.com/center/gridlist.html#fund\_etf](https://quote.eastmoney.com/center/gridlist.html#fund_etf)

[源码](../fund/fund_etf_em.go)

<a id="fundetfspotths"></a>

## FundEtfSpotThs

```go
func FundEtfSpotThs(date string) ([]map[string]interface{}, error)
```

FundEtfSpotThs 获取同花顺理财-基金数据-每日净值-ETF-实时行情 [https://fund.10jqka.com.cn/datacenter/jz/kfs/etf/](https://fund.10jqka.com.cn/datacenter/jz/kfs/etf/) 参数:

返回:

[源码](../fund/fund_etf_ths.go)

<a id="fundexchangerankem"></a>

## FundExchangeRankEm

```go
func FundExchangeRankEm() ([]map[string]interface{}, error)
```

FundExchangeRankEm 获取场内交易基金排名

[源码](../fund/fund_rank_em.go)

<a id="fundfeeem"></a>

## FundFeeEm

```go
func FundFeeEm(symbol, indicator string) ([][]string, error)
```

FundFeeEm 获取天天基金-基金档案-购买信息 [https://fundf10.eastmoney.com/jjfl\_015641.html](https://fundf10.eastmoney.com/jjfl_015641.html) indicator 可选值： "交易状态", "申购与赎回金额", "交易确认日", "运作费用", "认购费率（前端）", "认购费率（后端）", "申购费率（前端）", "赎回费率"

[源码](../fund/fund_fee_em.go)

<a id="fundfhem"></a>

## FundFhEm

```go
func FundFhEm(year string) ([]map[string]interface{}, error)
```

FundFhEm 获取天天基金网-基金数据-分红送配-基金分红 [https://fund.eastmoney.com/data/fundfenhong.html](https://fund.eastmoney.com/data/fundfenhong.html)

[源码](../fund/fund_fhsp_em.go)

<a id="fundfhrankem"></a>

## FundFhRankEm

```go
func FundFhRankEm() ([]map[string]interface{}, error)
```

FundFhRankEm 获取天天基金网-基金数据-分红送配-基金分红排行 [https://fund.eastmoney.com/data/fundleijifenhong.html](https://fund.eastmoney.com/data/fundleijifenhong.html)

[源码](../fund/fund_fhsp_em.go)

<a id="fundfinancialfunddailyem"></a>

## FundFinancialFundDailyEm

```go
func FundFinancialFundDailyEm() ([]map[string]interface{}, error)
```

[源码](../fund/fund_em.go)

<a id="fundfinancialfundinfoem"></a>

## FundFinancialFundInfoEm

```go
func FundFinancialFundInfoEm(symbol string) ([]map[string]interface{}, error)
```

FundFinancialFundInfoEm 东方财富网-天天基金网-基金数据-理财型基金-历史净值明细 [https://fundf10.eastmoney.com/jjjz\_000791.html](https://fundf10.eastmoney.com/jjjz_000791.html) 参数: symbol 理财型基金代码，可以通过 FundFinancialFundDailyEm() 来获取

[源码](../fund/fund_em.go)

<a id="fundgradedfunddailyem"></a>

## FundGradedFundDailyEm

```go
func FundGradedFundDailyEm() ([]map[string]interface{}, error)
```

FundGradedFundDailyEm 东方财富网-天天基金网-基金数据-分级基金净值 [https://fund.eastmoney.com/fjjj.html#1\_1\_\_0\_\_zdf,desc\_1](https://fund.eastmoney.com/fjjj.html#1_1__0__zdf,desc_1) 返回: 当前交易日的所有分级基金净值

[源码](../fund/fund_em.go)

<a id="fundgradedfundinfoem"></a>

## FundGradedFundInfoEm

```go
func FundGradedFundInfoEm(symbol string) ([]map[string]interface{}, error)
```

FundGradedFundInfoEm 东方财富网-天天基金网-基金数据-分级基金-历史净值明细 [https://fundf10.eastmoney.com/jjjz\_150232.html](https://fundf10.eastmoney.com/jjjz_150232.html) 参数: symbol 分级基金代码，可以通过 FundGradedFundDailyEm() 来获取

[源码](../fund/fund_em.go)

<a id="fundhistxq"></a>

## FundHistXq

```go
func FundHistXq(symbol string) ([]map[string]interface{}, error)
```

FundHistXq 获取雪球基金历史业绩数据 [https://danjuanfunds.com/djapi/fundx/base/fund/achievement/000001](https://danjuanfunds.com/djapi/fundx/base/fund/achievement/000001)

[源码](../fund/fund_xq.go)

<a id="fundhkfundhistem"></a>

## FundHkFundHistEm

```go
func FundHkFundHistEm(code, indicator string) ([]map[string]interface{}, error)
```

FundHkFundHistEm 东方财富网-天天基金网-基金数据-香港基金-历史净值明细(分红送配详情) [https://overseas.1234567.com.cn/f10/FundJz/968092#FHPS](https://overseas.1234567.com.cn/f10/FundJz/968092#FHPS) 参数:

[源码](../fund/fund_em.go)

<a id="fundhkrankem"></a>

## FundHkRankEm

```go
func FundHkRankEm() ([]map[string]interface{}, error)
```

FundHkRankEm 获取香港基金排名

[源码](../fund/fund_rank_em.go)

<a id="fundholdstructureem"></a>

## FundHoldStructureEm

```go
func FundHoldStructureEm(symbol string) ([]map[string]interface{}, error)
```

FundHoldStructureEm 获取基金持有人结构数据 [https://fund.eastmoney.com/data/cyrjglist.html](https://fund.eastmoney.com/data/cyrjglist.html)

[源码](../fund/fund_scale_em.go)

<a id="fundhqtimeem"></a>

## FundHqTimeEm

```go
func FundHqTimeEm(symbol string) ([]map[string]interface{}, error)
```

FundHqTimeEm Python源码中不存在此函数，可能是命名错误或已废弃

[源码](../fund/fund_em.go)

<a id="fundindividualdetailinfoem"></a>

## FundIndividualDetailInfoEm

```go
func FundIndividualDetailInfoEm(symbol, indicator string) (map[string]interface{}, error)
```

FundIndividualDetailInfoEm Python源码中不存在此函数，可能是命名错误或已废弃 注：雪球有类似函数 fund\_individual\_detail\_info\_xq，应在fund\_xq.go中实现

[源码](../fund/fund_em.go)

<a id="fundinfoindexem"></a>

## FundInfoIndexEm

```go
func FundInfoIndexEm(symbol, indicator string) ([]map[string]interface{}, error)
```

FundInfoIndexEm 获取指数型基金信息 [https://fund.eastmoney.com/trade/zs.html](https://fund.eastmoney.com/trade/zs.html) 参数: symbol (沪深指数/行业主题等), indicator (被动指数型/增强指数型)

[源码](../fund/fund_em.go)

<a id="fundinfoxq"></a>

## FundInfoXq

```go
func FundInfoXq(symbol string) (map[string]interface{}, error)
```

FundInfoXq 获取雪球基金基本信息 [https://danjuanfunds.com/djapi/fund/000001](https://danjuanfunds.com/djapi/fund/000001)

[源码](../fund/fund_xq.go)

<a id="fundlcxrankem"></a>

## FundLcxRankEm

```go
func FundLcxRankEm() ([]map[string]interface{}, error)
```

FundLcxRankEm 获取理财型基金排名

[源码](../fund/fund_rank_em.go)

<a id="fundlinghuopositionlg"></a>

## FundLinghuoPositionLg

```go
func FundLinghuoPositionLg() ([]map[string]interface{}, error)
```

FundLinghuoPositionLg 获取乐咕乐股灵活配置型基金仓位数据 [https://legulegu.com/stockdata/fund-position/pos-linghuo](https://legulegu.com/stockdata/fund-position/pos-linghuo)

[源码](../fund/fund_position_lg.go)

<a id="fundlofhistem"></a>

## FundLofHistEm

```go
func FundLofHistEm(symbol, period, startDate, endDate, adjust string) ([]map[string]interface{}, error)
```

FundLofHistEm 获取LOF历史行情数据 参数:

[源码](../fund/fund_lof_em.go)

<a id="fundlofhistminem"></a>

## FundLofHistMinEm

```go
func FundLofHistMinEm(symbol, startDate, endDate, period, adjust string) ([]map[string]interface{}, error)
```

FundLofHistMinEm 获取LOF分钟级别行情数据 参数:

[源码](../fund/fund_lof_em.go)

<a id="fundlofspotem"></a>

## FundLofSpotEm

```go
func FundLofSpotEm() ([]map[string]interface{}, error)
```

FundLofSpotEm 获取LOF实时行情数据 [https://quote.eastmoney.com/center/gridlist.html#fund\_lof](https://quote.eastmoney.com/center/gridlist.html#fund_lof)

[源码](../fund/fund_lof_em.go)

<a id="fundmanagerem"></a>

## FundManagerEm

```go
func FundManagerEm() ([]map[string]interface{}, error)
```

FundManagerEm 获取天天基金网-基金数据-基金经理大全 [https://fund.eastmoney.com/manager/default.html](https://fund.eastmoney.com/manager/default.html) 返回:

[源码](../fund/fund_manager.go)

<a id="fundmarketxq"></a>

## FundMarketXq

```go
func FundMarketXq(symbol string) (map[string]interface{}, error)
```

FundMarketXq 获取雪球基金数据分析 [https://danjuanfunds.com/djapi/fund/base/quote/data/index/analysis/000001](https://danjuanfunds.com/djapi/fund/base/quote/data/index/analysis/000001)

[源码](../fund/fund_xq.go)

<a id="fundmoneyfunddailyem"></a>

## FundMoneyFundDailyEm

```go
func FundMoneyFundDailyEm() ([]map[string]interface{}, error)
```

FundMoneyFundDailyEm 东方财富网-天天基金网-基金数据-货币型基金收益 [https://fund.eastmoney.com/HBJJ\_pjsyl.html](https://fund.eastmoney.com/HBJJ_pjsyl.html)

[源码](../fund/fund_em.go)

<a id="fundmoneyfundinfoem"></a>

## FundMoneyFundInfoEm

```go
func FundMoneyFundInfoEm(symbol string) ([]map[string]interface{}, error)
```

[源码](../fund/fund_em.go)

<a id="fundmoneyrankem"></a>

## FundMoneyRankEm

```go
func FundMoneyRankEm() ([]map[string]interface{}, error)
```

FundMoneyRankEm 获取货币型基金排名

[源码](../fund/fund_rank_em.go)

<a id="fundnameem"></a>

## FundNameEm

```go
func FundNameEm() ([]map[string]interface{}, error)
```

FundNameEm 获取所有基金名称和类型 [https://fund.eastmoney.com/manager/default.html](https://fund.eastmoney.com/manager/default.html)

[源码](../fund/fund_em.go)

<a id="fundnetvaluexq"></a>

## FundNetValueXq

```go
func FundNetValueXq(symbol string) ([]map[string]interface{}, error)
```

FundNetValueXq 获取雪球基金盈利概率数据 [https://danjuanfunds.com/djapi/fundx/base/fund/profit/ratio/000001](https://danjuanfunds.com/djapi/fundx/base/fund/profit/ratio/000001)

[源码](../fund/fund_xq.go)

<a id="fundnewfoundem"></a>

## FundNewFoundEm

```go
func FundNewFoundEm() ([]map[string]interface{}, error)
```

FundNewFoundEm 获取基金数据-新发基金-新成立基金 [https://fund.eastmoney.com/data/xinfound.html](https://fund.eastmoney.com/data/xinfound.html) 返回:

[源码](../fund/fund_init_em.go)

<a id="fundopenfunddailyem"></a>

## FundOpenFundDailyEm

```go
func FundOpenFundDailyEm() ([]map[string]interface{}, error)
```

FundOpenFundDailyEm 获取当前交易日所有开放式基金净值 [https://fund.eastmoney.com/fund.html](https://fund.eastmoney.com/fund.html)

[源码](../fund/fund_em.go)

<a id="fundopenfundinfoem"></a>

## FundOpenFundInfoEm

```go
func FundOpenFundInfoEm(symbol, indicator, period string) ([]map[string]interface{}, error)
```

FundOpenFundInfoEm 东方财富网-天天基金网-基金数据-开放式基金净值 [https://fund.eastmoney.com/fund.html](https://fund.eastmoney.com/fund.html) 参数:

[源码](../fund/fund_em.go)

<a id="fundopenfundrankem"></a>

## FundOpenFundRankEm

```go
func FundOpenFundRankEm(symbol string) ([]map[string]interface{}, error)
```

FundOpenFundRankEm 获取开放式基金排名 参数: symbol 基金类型 "全部"、"股票型"、"混合型"、"债券型"、"指数型"、"QDII"、"LOF"、"FOF"

[源码](../fund/fund_rank_em.go)

<a id="fundoverviewem"></a>

## FundOverviewEm

```go
func FundOverviewEm(symbol string) (map[string]interface{}, error)
```

FundOverviewEm 获取天天基金-基金档案-基本概况 [https://fundf10.eastmoney.com/jbgk\_015641.html](https://fundf10.eastmoney.com/jbgk_015641.html) 参数:

返回:

[源码](../fund/fund_overview_em.go)

<a id="fundportfoliobondholdem"></a>

## FundPortfolioBondHoldEm

```go
func FundPortfolioBondHoldEm(symbol, date string) ([]map[string]interface{}, error)
```

FundPortfolioBondHoldEm 获取基金债券持仓 [https://fundf10.eastmoney.com/ccmx1\_000001.html](https://fundf10.eastmoney.com/ccmx1_000001.html)

[源码](../fund/fund_portfolio_em.go)

<a id="fundportfoliochangeem"></a>

## FundPortfolioChangeEm

```go
func FundPortfolioChangeEm(symbol, indicator, date string) ([]map[string]interface{}, error)
```

FundPortfolioChangeEm 获取基金持仓变动 [https://fundf10.eastmoney.com/ccbd\_000001.html](https://fundf10.eastmoney.com/ccbd_000001.html) indicator: choice of {"累计买入", "累计卖出"}

[源码](../fund/fund_portfolio_em.go)

<a id="fundportfolioholdem"></a>

## FundPortfolioHoldEm

```go
func FundPortfolioHoldEm(symbol, date string) ([]map[string]interface{}, error)
```

FundPortfolioHoldEm 获取基金股票持仓

[源码](../fund/fund_portfolio_em.go)

<a id="fundportfolioindustryallocationem"></a>

## FundPortfolioIndustryAllocationEm

```go
func FundPortfolioIndustryAllocationEm(symbol, date string) ([]map[string]interface{}, error)
```

FundPortfolioIndustryAllocationEm 获取基金行业配置

[源码](../fund/fund_portfolio_em.go)

<a id="fundportfolioxq"></a>

## FundPortfolioXq

```go
func FundPortfolioXq(symbol string) ([]map[string]interface{}, error)
```

FundPortfolioXq 获取雪球基金持仓数据 [https://danjuanfunds.com/djapi/fundx/base/fund/record/asset/percent](https://danjuanfunds.com/djapi/fundx/base/fund/record/asset/percent)

[源码](../fund/fund_xq.go)

<a id="fundpurchaseem"></a>

## FundPurchaseEm

```go
func FundPurchaseEm() ([]map[string]interface{}, error)
```

FundPurchaseEm 获取基金申购状态 [https://fund.eastmoney.com/Fund\_sgzt\_bzdm.html](https://fund.eastmoney.com/Fund_sgzt_bzdm.html)

[源码](../fund/fund_em.go)

<a id="fundratingall"></a>

## FundRatingAll

```go
func FundRatingAll() ([]map[string]interface{}, error)
```

FundRatingAll 获取全部基金评级数据

[源码](../fund/fund_rating.go)

<a id="fundratingja"></a>

## FundRatingJa

```go
func FundRatingJa(date string) ([]map[string]interface{}, error)
```

FundRatingJa 获取济安金信评级 参数: date 评级日期，如 "20230331"

[源码](../fund/fund_rating.go)

<a id="fundratingsh"></a>

## FundRatingSh

```go
func FundRatingSh(date string) ([]map[string]interface{}, error)
```

FundRatingSh 获取上海证券评级 参数: date 评级日期，如 "20230630"

[源码](../fund/fund_rating.go)

<a id="fundratingzs"></a>

## FundRatingZs

```go
func FundRatingZs(date string) ([]map[string]interface{}, error)
```

FundRatingZs 获取招商证券评级 参数: date 评级日期，如 "20230331"

[源码](../fund/fund_rating.go)

<a id="fundreportassetallocationcninfo"></a>

## FundReportAssetAllocationCninfo

```go
func FundReportAssetAllocationCninfo() ([]map[string]interface{}, error)
```

FundReportAssetAllocationCninfo 巨潮资讯-数据中心-专题统计-基金报表-基金资产配置 [https://webapi.cninfo.com.cn/#/thematicStatistics](https://webapi.cninfo.com.cn/#/thematicStatistics)

[源码](../fund/fund_report_cninfo.go)

<a id="fundreportcombinecninfo"></a>

## FundReportCombineCninfo

```go
func FundReportCombineCninfo(symbol string) (map[string]interface{}, error)
```

FundReportCombineCninfo Python源码中不存在此函数，可能是命名错误或已废弃

[源码](../fund/fund_report_cninfo.go)

<a id="fundreportindustryallocationcninfo"></a>

## FundReportIndustryAllocationCninfo

```go
func FundReportIndustryAllocationCninfo(date string) ([]map[string]interface{}, error)
```

FundReportIndustryAllocationCninfo 巨潮资讯-数据中心-专题统计-基金报表-基金行业配置 [https://webapi.cninfo.com.cn/#/thematicStatistics](https://webapi.cninfo.com.cn/#/thematicStatistics) 参数: date 报告时间，格式: "YYYYMMDD"，如"20210630"

[源码](../fund/fund_report_cninfo.go)

<a id="fundreportstockcninfo"></a>

## FundReportStockCninfo

```go
func FundReportStockCninfo(date string) ([]map[string]interface{}, error)
```

FundReportStockCninfo 巨潮资讯-数据中心-专题统计-基金报表-基金重仓股 [https://webapi.cninfo.com.cn/#/thematicStatistics](https://webapi.cninfo.com.cn/#/thematicStatistics) 参数: date 报告时间，格式: "YYYYMMDD"，如"20210630"

[源码](../fund/fund_report_cninfo.go)

<a id="fundscalechangeem"></a>

## FundScaleChangeEm

```go
func FundScaleChangeEm(symbol string) ([]map[string]interface{}, error)
```

FundScaleChangeEm 获取基金规模变动数据 [https://fund.eastmoney.com/data/gmbdlist.html](https://fund.eastmoney.com/data/gmbdlist.html)

[源码](../fund/fund_scale_em.go)

<a id="fundscaleclosesina"></a>

## FundScaleCloseSina

```go
func FundScaleCloseSina() ([]map[string]interface{}, error)
```

FundScaleCloseSina 获取新浪封闭式基金规模数据 [https://vip.stock.finance.sina.com.cn/fund\_center/index.html#jjhqetf](https://vip.stock.finance.sina.com.cn/fund_center/index.html#jjhqetf)

[源码](../fund/fund_scale_sina.go)

<a id="fundscaleopensina"></a>

## FundScaleOpenSina

```go
func FundScaleOpenSina(symbol string) ([]map[string]interface{}, error)
```

FundScaleOpenSina 获取新浪开放式基金规模数据 [https://vip.stock.finance.sina.com.cn/fund\_center/index.html#jjhqetf](https://vip.stock.finance.sina.com.cn/fund_center/index.html#jjhqetf) 参数: symbol choice of {"股票型基金", "混合型基金", "债券型基金", "货币型基金", "QDII基金"}

[源码](../fund/fund_scale_sina.go)

<a id="fundscalestructuredsina"></a>

## FundScaleStructuredSina

```go
func FundScaleStructuredSina() ([]map[string]interface{}, error)
```

FundScaleStructuredSina 获取新浪分级基金规模数据 [https://vip.stock.finance.sina.com.cn/fund\_center/index.html#jjgmfjall](https://vip.stock.finance.sina.com.cn/fund_center/index.html#jjgmfjall)

[源码](../fund/fund_scale_sina.go)

<a id="fundsearchxq"></a>

## FundSearchXq

```go
func FundSearchXq(keyword string) ([]map[string]interface{}, error)
```

FundSearchXq 获取雪球基金交易规则 [https://danjuanfunds.com/djapi/fund/detail/000001](https://danjuanfunds.com/djapi/fund/detail/000001)

[源码](../fund/fund_xq.go)

<a id="fundstockpositionlg"></a>

## FundStockPositionLg

```go
func FundStockPositionLg(date string) ([]map[string]interface{}, error)
```

FundStockPositionLg 获取乐咕乐股基金股票型基金仓位数据 [https://legulegu.com/stockdata/fund-position/pos-stock](https://legulegu.com/stockdata/fund-position/pos-stock)

[源码](../fund/fund_position_lg.go)

<a id="fundvalueestimationem"></a>

## FundValueEstimationEm

```go
func FundValueEstimationEm(symbol string) ([]map[string]interface{}, error)
```

[源码](../fund/fund_em.go)
