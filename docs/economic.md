<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# economic

[API 索引](README.md) · [Go 源码](../economic) · [维护说明](maintenance.md)

## 目录

- [`CryptoJSSpot`](#cryptojsspot)
- [`MacroAustraliaBankRate`](#macroaustraliabankrate)
- [`MacroAustraliaCPIQuarterly`](#macroaustraliacpiquarterly)
- [`MacroAustraliaCPIYearly`](#macroaustraliacpiyearly)
- [`MacroAustraliaPPIQuarterly`](#macroaustraliappiquarterly)
- [`MacroAustraliaRetailRateMonthly`](#macroaustraliaretailratemonthly)
- [`MacroAustraliaTrade`](#macroaustraliatrade)
- [`MacroAustraliaUnemploymentRate`](#macroaustraliaunemploymentrate)
- [`MacroBankAustraliaInterestRate`](#macrobankaustraliainterestrate)
- [`MacroBankBrazilInterestRate`](#macrobankbrazilinterestrate)
- [`MacroBankChinaInterestRate`](#macrobankchinainterestrate)
- [`MacroBankEnglishInterestRate`](#macrobankenglishinterestrate)
- [`MacroBankEuroInterestRate`](#macrobankeurointerestrate)
- [`MacroBankIndiaInterestRate`](#macrobankindiainterestrate)
- [`MacroBankJapanInterestRate`](#macrobankjapaninterestrate)
- [`MacroBankNewzealandInterestRate`](#macrobanknewzealandinterestrate)
- [`MacroBankRussiaInterestRate`](#macrobankrussiainterestrate)
- [`MacroBankSwitzerlandInterestRate`](#macrobankswitzerlandinterestrate)
- [`MacroBankUsaInterestRate`](#macrobankusainterestrate)
- [`MacroCNBS`](#macrocnbs)
- [`MacroCanadaBankRate`](#macrocanadabankrate)
- [`MacroCanadaCPIMonthly`](#macrocanadacpimonthly)
- [`MacroCanadaCPIYearly`](#macrocanadacpiyearly)
- [`MacroCanadaCoreCPIMonthly`](#macrocanadacorecpimonthly)
- [`MacroCanadaCoreCPIYearly`](#macrocanadacorecpiyearly)
- [`MacroCanadaGDPMonthly`](#macrocanadagdpmonthly)
- [`MacroCanadaNewHouseRate`](#macrocanadanewhouserate)
- [`MacroCanadaRetailRateMonthly`](#macrocanadaretailratemonthly)
- [`MacroCanadaTrade`](#macrocanadatrade)
- [`MacroCanadaUnemploymentRate`](#macrocanadaunemploymentrate)
- [`MacroChinaAgriculturalIndex`](#macrochinaagriculturalindex)
- [`MacroChinaAgriculturalProduct`](#macrochinaagriculturalproduct)
- [`MacroChinaAuReport`](#macrochinaaureport)
- [`MacroChinaBDTIIndex`](#macrochinabdtiindex)
- [`MacroChinaBSIIndex`](#macrochinabsiindex)
- [`MacroChinaBankFinancing`](#macrochinabankfinancing)
- [`MacroChinaCPI`](#macrochinacpi)
- [`MacroChinaCPIMonthly`](#macrochinacpimonthly)
- [`MacroChinaCPIYearly`](#macrochinacpiyearly)
- [`MacroChinaCentralBankBalance`](#macrochinacentralbankbalance)
- [`MacroChinaCommodityPriceIndex`](#macrochinacommoditypriceindex)
- [`MacroChinaConstructionIndex`](#macrochinaconstructionindex)
- [`MacroChinaConstructionPriceIndex`](#macrochinaconstructionpriceindex)
- [`MacroChinaConsumerGoodsRetail`](#macrochinaconsumergoodsretail)
- [`MacroChinaCxPMIYearly`](#macrochinacxpmiyearly)
- [`MacroChinaCxServicesPMIYearly`](#macrochinacxservicespmiyearly)
- [`MacroChinaCzsr`](#macrochinaczsr)
- [`MacroChinaDailyEnergy`](#macrochinadailyenergy)
- [`MacroChinaEnergyIndex`](#macrochinaenergyindex)
- [`MacroChinaEnterpriseBoomIndex`](#macrochinaenterpriseboomindex)
- [`MacroChinaExportsYoY`](#macrochinaexportsyoy)
- [`MacroChinaFDI`](#macrochinafdi)
- [`MacroChinaForeignExchangeGold`](#macrochinaforeignexchangegold)
- [`MacroChinaFreightIndex`](#macrochinafreightindex)
- [`MacroChinaFxGold`](#macrochinafxgold)
- [`MacroChinaFxReservesYearly`](#macrochinafxreservesyearly)
- [`MacroChinaGDP`](#macrochinagdp)
- [`MacroChinaGDPYearly`](#macrochinagdpyearly)
- [`MacroChinaGdzctz`](#macrochinagdzctz)
- [`MacroChinaGyzjz`](#macrochinagyzjz)
- [`MacroChinaHKBuildingAmount`](#macrochinahkbuildingamount)
- [`MacroChinaHKBuildingVolume`](#macrochinahkbuildingvolume)
- [`MacroChinaHKCPI`](#macrochinahkcpi)
- [`MacroChinaHKCPIRatio`](#macrochinahkcpiratio)
- [`MacroChinaHKCore`](#macrochinahkcore)
- [`MacroChinaHKGBP`](#macrochinahkgbp)
- [`MacroChinaHKGBPRatio`](#macrochinahkgbpratio)
- [`MacroChinaHKMarketInfo`](#macrochinahkmarketinfo)
- [`MacroChinaHKPPI`](#macrochinahkppi)
- [`MacroChinaHKRateOfUnemployment`](#macrochinahkrateofunemployment)
- [`MacroChinaHKTradeDiffRatio`](#macrochinahktradediffratio)
- [`MacroChinaHgjck`](#macrochinahgjck)
- [`MacroChinaImportsYoY`](#macrochinaimportsyoy)
- [`MacroChinaIndustrialProductionYoY`](#macrochinaindustrialproductionyoy)
- [`MacroChinaInsurance`](#macrochinainsurance)
- [`MacroChinaInsuranceIncome`](#macrochinainsuranceincome)
- [`MacroChinaInternationalTourismFx`](#macrochinainternationaltourismfx)
- [`MacroChinaLPIIndex`](#macrochinalpiindex)
- [`MacroChinaLPR`](#macrochinalpr)
- [`MacroChinaM2Yearly`](#macrochinam2yearly)
- [`MacroChinaMarketMarginSH`](#macrochinamarketmarginsh)
- [`MacroChinaMarketMarginSZ`](#macrochinamarketmarginsz)
- [`MacroChinaMobileNumber`](#macrochinamobilenumber)
- [`MacroChinaMoneySupply`](#macrochinamoneysupply)
- [`MacroChinaNBSNation`](#macrochinanbsnation)
- [`MacroChinaNBSRegion`](#macrochinanbsregion)
- [`MacroChinaNationalTaxReceipts`](#macrochinanationaltaxreceipts)
- [`MacroChinaNewFinancialCredit`](#macrochinanewfinancialcredit)
- [`MacroChinaNewHousePrice`](#macrochinanewhouseprice)
- [`MacroChinaNonManPMI`](#macrochinanonmanpmi)
- [`MacroChinaPMI`](#macrochinapmi)
- [`MacroChinaPMIYearly`](#macrochinapmiyearly)
- [`MacroChinaPPI`](#macrochinappi)
- [`MacroChinaPPIYearly`](#macrochinappiyearly)
- [`MacroChinaPassengerLoadFactor`](#macrochinapassengerloadfactor)
- [`MacroChinaPostalTelecommunicational`](#macrochinapostaltelecommunicational)
- [`MacroChinaQyspjg`](#macrochinaqyspjg)
- [`MacroChinaRMB`](#macrochinarmb)
- [`MacroChinaRealEstate`](#macrochinarealestate)
- [`MacroChinaReserveRequirementRatio`](#macrochinareserverequirementratio)
- [`MacroChinaRetailPriceIndex`](#macrochinaretailpriceindex)
- [`MacroChinaShiborAll`](#macrochinashiborall)
- [`MacroChinaShrzgm`](#macrochinashrzgm)
- [`MacroChinaSocietyElectricity`](#macrochinasocietyelectricity)
- [`MacroChinaSocietyTrafficVolume`](#macrochinasocietytrafficvolume)
- [`MacroChinaStockMarketCap`](#macrochinastockmarketcap)
- [`MacroChinaSupplyOfMoney`](#macrochinasupplyofmoney)
- [`MacroChinaTradeBalance`](#macrochinatradebalance)
- [`MacroChinaUrbanUnemployment`](#macrochinaurbanunemployment)
- [`MacroChinaVegetableBasket`](#macrochinavegetablebasket)
- [`MacroChinaWbck`](#macrochinawbck)
- [`MacroChinaWhxd`](#macrochinawhxd)
- [`MacroChinaXfzxx`](#macrochinaxfzxx)
- [`MacroChinaYwElectronicIndex`](#macrochinaywelectronicindex)
- [`MacroConsGold`](#macroconsgold)
- [`MacroConsOpecMonth`](#macroconsopecmonth)
- [`MacroConsOpecMonthWithLimit`](#macroconsopecmonthwithlimit)
- [`MacroConsSilver`](#macroconssilver)
- [`MacroEuroCPIMoM`](#macroeurocpimom)
- [`MacroEuroCPIYoY`](#macroeurocpiyoy)
- [`MacroEuroCurrentAccountMoM`](#macroeurocurrentaccountmom)
- [`MacroEuroEmploymentChangeQoQ`](#macroeuroemploymentchangeqoq)
- [`MacroEuroGDPYoY`](#macroeurogdpyoy)
- [`MacroEuroIndustrialProductionMoM`](#macroeuroindustrialproductionmom)
- [`MacroEuroLMEHolding`](#macroeurolmeholding)
- [`MacroEuroLMEStock`](#macroeurolmestock)
- [`MacroEuroManufacturingPMI`](#macroeuromanufacturingpmi)
- [`MacroEuroPPIMoM`](#macroeuroppimom)
- [`MacroEuroRetailSalesMoM`](#macroeuroretailsalesmom)
- [`MacroEuroSentixInvestorConfidence`](#macroeurosentixinvestorconfidence)
- [`MacroEuroServicesPMI`](#macroeuroservicespmi)
- [`MacroEuroTradeBalance`](#macroeurotradebalance)
- [`MacroEuroUnemploymentRateMoM`](#macroeurounemploymentratemom)
- [`MacroEuroZEWEconomicSentiment`](#macroeurozeweconomicsentiment)
- [`MacroFXSentiment`](#macrofxsentiment)
- [`MacroGermanyCPIMonthly`](#macrogermanycpimonthly)
- [`MacroGermanyCPIYearly`](#macrogermanycpiyearly)
- [`MacroGermanyCore`](#macrogermanycore)
- [`MacroGermanyGDP`](#macrogermanygdp)
- [`MacroGermanyIFO`](#macrogermanyifo)
- [`MacroGermanyRetailSaleMonthly`](#macrogermanyretailsalemonthly)
- [`MacroGermanyRetailSaleYearly`](#macrogermanyretailsaleyearly)
- [`MacroGermanyTradeAdjusted`](#macrogermanytradeadjusted)
- [`MacroGermanyZEW`](#macrogermanyzew)
- [`MacroInfoWS`](#macroinfows)
- [`MacroJapanBankRate`](#macrojapanbankrate)
- [`MacroJapanCPIYearly`](#macrojapancpiyearly)
- [`MacroJapanCore`](#macrojapancore)
- [`MacroJapanCoreCPIYearly`](#macrojapancorecpiyearly)
- [`MacroJapanHeadIndicator`](#macrojapanheadindicator)
- [`MacroJapanUnemploymentRate`](#macrojapanunemploymentrate)
- [`MacroRMBDeposit`](#macrormbdeposit)
- [`MacroRMBLoan`](#macrormbloan)
- [`MacroShippingBCI`](#macroshippingbci)
- [`MacroShippingBCTI`](#macroshippingbcti)
- [`MacroShippingBDI`](#macroshippingbdi)
- [`MacroShippingBPI`](#macroshippingbpi)
- [`MacroStockFinance`](#macrostockfinance)
- [`MacroSwissBankRate`](#macroswissbankrate)
- [`MacroSwissCPIYearly`](#macroswisscpiyearly)
- [`MacroSwissCore`](#macroswisscore)
- [`MacroSwissGDPQuarterly`](#macroswissgdpquarterly)
- [`MacroSwissGDPYearly`](#macroswissgdpyearly)
- [`MacroSwissSVME`](#macroswisssvme)
- [`MacroSwissTrade`](#macroswisstrade)
- [`MacroUKBankRate`](#macroukbankrate)
- [`MacroUKCPIMonthly`](#macroukcpimonthly)
- [`MacroUKCPIYearly`](#macroukcpiyearly)
- [`MacroUKCore`](#macroukcore)
- [`MacroUKCoreCPIMonthly`](#macroukcorecpimonthly)
- [`MacroUKCoreCPIYearly`](#macroukcorecpiyearly)
- [`MacroUKGDPQuarterly`](#macroukgdpquarterly)
- [`MacroUKGDPYearly`](#macroukgdpyearly)
- [`MacroUKHalifaxMonthly`](#macroukhalifaxmonthly)
- [`MacroUKHalifaxYearly`](#macroukhalifaxyearly)
- [`MacroUKRetailMonthly`](#macroukretailmonthly)
- [`MacroUKRetailYearly`](#macroukretailyearly)
- [`MacroUKRightmoveMonthly`](#macroukrightmovemonthly)
- [`MacroUKRightmoveYearly`](#macroukrightmoveyearly)
- [`MacroUKTrade`](#macrouktrade)
- [`MacroUKUnemploymentRate`](#macroukunemploymentrate)
- [`MacroUsaAdpEmployment`](#macrousaadpemployment)
- [`MacroUsaApiCrudeStock`](#macrousaapicrudestock)
- [`MacroUsaBuildingPermits`](#macrousabuildingpermits)
- [`MacroUsaBusinessInventories`](#macrousabusinessinventories)
- [`MacroUsaCbConsumerConfidence`](#macrousacbconsumerconfidence)
- [`MacroUsaCftcCHolding`](#macrousacftccholding)
- [`MacroUsaCftcMerchantCurrencyHolding`](#macrousacftcmerchantcurrencyholding)
- [`MacroUsaCftcMerchantGoodsHolding`](#macrousacftcmerchantgoodsholding)
- [`MacroUsaCftcNcHolding`](#macrousacftcncholding)
- [`MacroUsaCmeMerchantGoodsHolding`](#macrousacmemerchantgoodsholding)
- [`MacroUsaCoreCpiMonthly`](#macrousacorecpimonthly)
- [`MacroUsaCorePcePrice`](#macrousacorepceprice)
- [`MacroUsaCorePpi`](#macrousacoreppi)
- [`MacroUsaCpiMonthly`](#macrousacpimonthly)
- [`MacroUsaCpiYoy`](#macrousacpiyoy)
- [`MacroUsaCrudeInner`](#macrousacrudeinner)
- [`MacroUsaCurrentAccount`](#macrousacurrentaccount)
- [`MacroUsaDurableGoodsOrders`](#macrousadurablegoodsorders)
- [`MacroUsaEiaCrudeRate`](#macrousaeiacruderate)
- [`MacroUsaExistHomeSales`](#macrousaexisthomesales)
- [`MacroUsaExportPrice`](#macrousaexportprice)
- [`MacroUsaFactoryOrders`](#macrousafactoryorders)
- [`MacroUsaGdpMonthly`](#macrousagdpmonthly)
- [`MacroUsaHousePriceIndex`](#macrousahousepriceindex)
- [`MacroUsaHouseStarts`](#macrousahousestarts)
- [`MacroUsaImportPrice`](#macrousaimportprice)
- [`MacroUsaIndustrialProduction`](#macrousaindustrialproduction)
- [`MacroUsaInitialJobless`](#macrousainitialjobless)
- [`MacroUsaIsmNonPmi`](#macrousaismnonpmi)
- [`MacroUsaIsmPmi`](#macrousaismpmi)
- [`MacroUsaJobCuts`](#macrousajobcuts)
- [`MacroUsaLmci`](#macrousalmci)
- [`MacroUsaMichiganConsumerSentiment`](#macrousamichiganconsumersentiment)
- [`MacroUsaNahbHouseMarketIndex`](#macrousanahbhousemarketindex)
- [`MacroUsaNewHomeSales`](#macrousanewhomesales)
- [`MacroUsaNfibSmallBusiness`](#macrousanfibsmallbusiness)
- [`MacroUsaNonFarm`](#macrousanonfarm)
- [`MacroUsaPendingHomeSales`](#macrousapendinghomesales)
- [`MacroUsaPersonalSpending`](#macrousapersonalspending)
- [`MacroUsaPhs`](#macrousaphs)
- [`MacroUsaPmi`](#macrousapmi)
- [`MacroUsaPpi`](#macrousappi)
- [`MacroUsaRealConsumerSpending`](#macrousarealconsumerspending)
- [`MacroUsaRetailSales`](#macrousaretailsales)
- [`MacroUsaRigCount`](#macrousarigcount)
- [`MacroUsaServicesPmi`](#macrousaservicespmi)
- [`MacroUsaSpcs20`](#macrousaspcs20)
- [`MacroUsaTradeBalance`](#macrousatradebalance)
- [`MacroUsaUnemploymentRate`](#macrousaunemploymentrate)

<a id="cryptojsspot"></a>

## CryptoJSSpot

```go
func CryptoJSSpot() (dataframe.DataFrame, error)
```

CryptoJSSpot 主流加密货币的实时行情数据

数据源: [https://datacenter.jin10.com/reportType/dc\_bitcoin\_current](https://datacenter.jin10.com/reportType/dc_bitcoin_current)

返回:

  - dataframe.DataFrame: 加密货币实时行情数据
  - error: 错误信息

[源码](../economic/macro_other.go)

<a id="macroaustraliabankrate"></a>

## MacroAustraliaBankRate

```go
func MacroAustraliaBankRate() (dataframe.DataFrame, error)
```

MacroAustraliaBankRate 东方财富-经济数据-澳大利亚-央行公布利率决议

返回:

  - dataframe.DataFrame: 央行公布利率决议数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_6.html](https://data.eastmoney.com/cjsj/foreign_5_6.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliacpiquarterly"></a>

## MacroAustraliaCPIQuarterly

```go
func MacroAustraliaCPIQuarterly() (dataframe.DataFrame, error)
```

MacroAustraliaCPIQuarterly 东方财富-经济数据-澳大利亚-消费者物价指数季率

返回:

  - dataframe.DataFrame: 消费者物价指数季率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_4.html](https://data.eastmoney.com/cjsj/foreign_5_4.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliacpiyearly"></a>

## MacroAustraliaCPIYearly

```go
func MacroAustraliaCPIYearly() (dataframe.DataFrame, error)
```

MacroAustraliaCPIYearly 东方财富-经济数据-澳大利亚-消费者物价指数年率

返回:

  - dataframe.DataFrame: 消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_5.html](https://data.eastmoney.com/cjsj/foreign_5_5.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliappiquarterly"></a>

## MacroAustraliaPPIQuarterly

```go
func MacroAustraliaPPIQuarterly() (dataframe.DataFrame, error)
```

MacroAustraliaPPIQuarterly 东方财富-经济数据-澳大利亚-生产者物价指数季率

返回:

  - dataframe.DataFrame: 生产者物价指数季率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_3.html](https://data.eastmoney.com/cjsj/foreign_5_3.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliaretailratemonthly"></a>

## MacroAustraliaRetailRateMonthly

```go
func MacroAustraliaRetailRateMonthly() (dataframe.DataFrame, error)
```

MacroAustraliaRetailRateMonthly 东方财富-经济数据-澳大利亚-零售销售月率

返回:

  - dataframe.DataFrame: 零售销售月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_0.html](https://data.eastmoney.com/cjsj/foreign_5_0.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliatrade"></a>

## MacroAustraliaTrade

```go
func MacroAustraliaTrade() (dataframe.DataFrame, error)
```

MacroAustraliaTrade 东方财富-经济数据-澳大利亚-贸易帐

返回:

  - dataframe.DataFrame: 贸易帐数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_1.html](https://data.eastmoney.com/cjsj/foreign_5_1.html)

[源码](../economic/macro_australia.go)

<a id="macroaustraliaunemploymentrate"></a>

## MacroAustraliaUnemploymentRate

```go
func MacroAustraliaUnemploymentRate() (dataframe.DataFrame, error)
```

MacroAustraliaUnemploymentRate 东方财富-经济数据-澳大利亚-失业率

返回:

  - dataframe.DataFrame: 失业率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_5\_2.html](https://data.eastmoney.com/cjsj/foreign_5_2.html)

[源码](../economic/macro_australia.go)

<a id="macrobankaustraliainterestrate"></a>

## MacroBankAustraliaInterestRate

```go
func MacroBankAustraliaInterestRate() ([]InterestRateItem, error)
```

MacroBankAustraliaInterestRate 澳洲联储利率决议报告 数据区间从 1980-02-01 至今 [https://datacenter.jin10.com/reportType/dc\_australia\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_australia_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankbrazilinterestrate"></a>

## MacroBankBrazilInterestRate

```go
func MacroBankBrazilInterestRate() ([]InterestRateItem, error)
```

MacroBankBrazilInterestRate 巴西央行利率决议报告 数据区间从 2008-02-01 至今 [https://datacenter.jin10.com/reportType/dc\_brazil\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_brazil_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankchinainterestrate"></a>

## MacroBankChinaInterestRate

```go
func MacroBankChinaInterestRate() ([]InterestRateItem, error)
```

MacroBankChinaInterestRate 中国央行利率决议报告 数据区间从 1999-01-05 至今 [https://datacenter.jin10.com/reportType/dc\_china\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_china_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankenglishinterestrate"></a>

## MacroBankEnglishInterestRate

```go
func MacroBankEnglishInterestRate() ([]InterestRateItem, error)
```

MacroBankEnglishInterestRate 英国央行利率决议报告 数据区间从 1970-01-01 至今 [https://datacenter.jin10.com/reportType/dc\_english\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_english_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankeurointerestrate"></a>

## MacroBankEuroInterestRate

```go
func MacroBankEuroInterestRate() ([]InterestRateItem, error)
```

MacroBankEuroInterestRate 欧洲央行利率决议报告 数据区间从 1999-01-01 至今 [https://datacenter.jin10.com/reportType/dc\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankindiainterestrate"></a>

## MacroBankIndiaInterestRate

```go
func MacroBankIndiaInterestRate() ([]InterestRateItem, error)
```

MacroBankIndiaInterestRate 印度央行利率决议报告 数据区间从 2000-08-01 至今 [https://datacenter.jin10.com/reportType/dc\_india\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_india_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankjapaninterestrate"></a>

## MacroBankJapanInterestRate

```go
func MacroBankJapanInterestRate() ([]InterestRateItem, error)
```

MacroBankJapanInterestRate 日本央行利率决议报告 数据区间从 2008-02-14 至今 [https://datacenter.jin10.com/reportType/dc\_japan\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_japan_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobanknewzealandinterestrate"></a>

## MacroBankNewzealandInterestRate

```go
func MacroBankNewzealandInterestRate() ([]InterestRateItem, error)
```

MacroBankNewzealandInterestRate 新西兰联储利率决议报告 数据区间从 1999-04-01 至今 [https://datacenter.jin10.com/reportType/dc\_newzealand\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_newzealand_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankrussiainterestrate"></a>

## MacroBankRussiaInterestRate

```go
func MacroBankRussiaInterestRate() ([]InterestRateItem, error)
```

MacroBankRussiaInterestRate 俄罗斯央行利率决议报告 数据区间从 2003-06-01 至今 [https://datacenter.jin10.com/reportType/dc\_russia\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_russia_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankswitzerlandinterestrate"></a>

## MacroBankSwitzerlandInterestRate

```go
func MacroBankSwitzerlandInterestRate() ([]InterestRateItem, error)
```

MacroBankSwitzerlandInterestRate 瑞士央行利率决议报告 数据区间从 2008-03-13 至今 [https://datacenter.jin10.com/reportType/dc\_switzerland\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_switzerland_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrobankusainterestrate"></a>

## MacroBankUsaInterestRate

```go
func MacroBankUsaInterestRate() ([]InterestRateItem, error)
```

MacroBankUsaInterestRate 美联储利率决议报告 数据区间从 1982-09-27 至今 [https://datacenter.jin10.com/reportType/dc\_usa\_interest\_rate\_decision](https://datacenter.jin10.com/reportType/dc_usa_interest_rate_decision)

[源码](../economic/macro_bank_em.go)

<a id="macrocnbs"></a>

## MacroCNBS

```go
func MacroCNBS() (dataframe.DataFrame, error)
```

MacroCNBS 国家金融与发展实验室-中国宏观杠杆率数据

数据源: [http://114.115.232.154:8080/](http://114.115.232.154:8080/)

返回:

  - dataframe.DataFrame: 中国宏观杠杆率数据
  - error: 错误信息

[源码](../economic/marco_cnbs.go)

<a id="macrocanadabankrate"></a>

## MacroCanadaBankRate

```go
func MacroCanadaBankRate() (dataframe.DataFrame, error)
```

MacroCanadaBankRate 东方财富-经济数据-加拿大-央行公布利率决议

返回:

  - dataframe.DataFrame: 央行公布利率决议数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_4.html](https://data.eastmoney.com/cjsj/foreign_7_4.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadacpimonthly"></a>

## MacroCanadaCPIMonthly

```go
func MacroCanadaCPIMonthly() (dataframe.DataFrame, error)
```

MacroCanadaCPIMonthly 东方财富-经济数据-加拿大-消费者物价指数月率

返回:

  - dataframe.DataFrame: 消费者物价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_8.html](https://data.eastmoney.com/cjsj/foreign_7_8.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadacpiyearly"></a>

## MacroCanadaCPIYearly

```go
func MacroCanadaCPIYearly() (dataframe.DataFrame, error)
```

MacroCanadaCPIYearly 东方财富-经济数据-加拿大-消费者物价指数年率

返回:

  - dataframe.DataFrame: 消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_7.html](https://data.eastmoney.com/cjsj/foreign_7_7.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadacorecpimonthly"></a>

## MacroCanadaCoreCPIMonthly

```go
func MacroCanadaCoreCPIMonthly() (dataframe.DataFrame, error)
```

MacroCanadaCoreCPIMonthly 东方财富-经济数据-加拿大-核心消费者物价指数月率

返回:

  - dataframe.DataFrame: 核心消费者物价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_6.html](https://data.eastmoney.com/cjsj/foreign_7_6.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadacorecpiyearly"></a>

## MacroCanadaCoreCPIYearly

```go
func MacroCanadaCoreCPIYearly() (dataframe.DataFrame, error)
```

MacroCanadaCoreCPIYearly 东方财富-经济数据-加拿大-核心消费者物价指数年率

返回:

  - dataframe.DataFrame: 核心消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_5.html](https://data.eastmoney.com/cjsj/foreign_7_5.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadagdpmonthly"></a>

## MacroCanadaGDPMonthly

```go
func MacroCanadaGDPMonthly() (dataframe.DataFrame, error)
```

MacroCanadaGDPMonthly 东方财富-经济数据-加拿大-GDP月率

返回:

  - dataframe.DataFrame: GDP月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_9.html](https://data.eastmoney.com/cjsj/foreign_7_9.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadanewhouserate"></a>

## MacroCanadaNewHouseRate

```go
func MacroCanadaNewHouseRate() (dataframe.DataFrame, error)
```

MacroCanadaNewHouseRate 东方财富-经济数据-加拿大-新屋开工

返回:

  - dataframe.DataFrame: 新屋开工数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_0.html](https://data.eastmoney.com/cjsj/foreign_7_0.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadaretailratemonthly"></a>

## MacroCanadaRetailRateMonthly

```go
func MacroCanadaRetailRateMonthly() (dataframe.DataFrame, error)
```

MacroCanadaRetailRateMonthly 东方财富-经济数据-加拿大-零售销售月率

返回:

  - dataframe.DataFrame: 零售销售月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_3.html](https://data.eastmoney.com/cjsj/foreign_7_3.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadatrade"></a>

## MacroCanadaTrade

```go
func MacroCanadaTrade() (dataframe.DataFrame, error)
```

MacroCanadaTrade 东方财富-经济数据-加拿大-贸易帐

返回:

  - dataframe.DataFrame: 贸易帐数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_2.html](https://data.eastmoney.com/cjsj/foreign_7_2.html)

[源码](../economic/macro_canada.go)

<a id="macrocanadaunemploymentrate"></a>

## MacroCanadaUnemploymentRate

```go
func MacroCanadaUnemploymentRate() (dataframe.DataFrame, error)
```

MacroCanadaUnemploymentRate 东方财富-经济数据-加拿大-失业率

返回:

  - dataframe.DataFrame: 失业率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_7\_1.html](https://data.eastmoney.com/cjsj/foreign_7_1.html)

[源码](../economic/macro_canada.go)

<a id="macrochinaagriculturalindex"></a>

## MacroChinaAgriculturalIndex

```go
func MacroChinaAgriculturalIndex() (dataframe.DataFrame, error)
```

MacroChinaAgriculturalIndex 农副指数

返回:

  - dataframe.DataFrame: 农副指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00662535.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00662535.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinaagriculturalproduct"></a>

## MacroChinaAgriculturalProduct

```go
func MacroChinaAgriculturalProduct() (dataframe.DataFrame, error)
```

MacroChinaAgriculturalProduct 农产品批发价格200指数

返回:

  - dataframe.DataFrame: 农产品批发价格200指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00009856.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00009856.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinaaureport"></a>

## MacroChinaAuReport

```go
func MacroChinaAuReport() (dataframe.DataFrame, error)
```

MacroChinaAuReport 上海黄金交易所报告

返回:

  - dataframe.DataFrame: 上海黄金交易所报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_sge\_report](https://datacenter.jin10.com/reportType/dc_sge_report)

[源码](../economic/macro_china_part2.go)

<a id="macrochinabdtiindex"></a>

## MacroChinaBDTIIndex

```go
func MacroChinaBDTIIndex() (dataframe.DataFrame, error)
```

MacroChinaBDTIIndex 原油运输指数

返回:

  - dataframe.DataFrame: 原油运输指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107668.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107668.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinabsiindex"></a>

## MacroChinaBSIIndex

```go
func MacroChinaBSIIndex() (dataframe.DataFrame, error)
```

MacroChinaBSIIndex 超灵便型船运价指数

返回:

  - dataframe.DataFrame: 超灵便型船运价指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107667.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107667.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinabankfinancing"></a>

## MacroChinaBankFinancing

```go
func MacroChinaBankFinancing() (dataframe.DataFrame, error)
```

MacroChinaBankFinancing 银行理财产品发行数量

返回:

  - dataframe.DataFrame: 银行理财产品发行数量
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI01516267.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI01516267.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinacpi"></a>

## MacroChinaCPI

```go
func MacroChinaCPI() (dataframe.DataFrame, error)
```

MacroChinaCPI 东方财富-中国居民消费价格指数

返回:

  - dataframe.DataFrame: 中国居民消费价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/cpi.html](https://data.eastmoney.com/cjsj/cpi.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinacpimonthly"></a>

## MacroChinaCPIMonthly

```go
func MacroChinaCPIMonthly() (dataframe.DataFrame, error)
```

MacroChinaCPIMonthly 金十数据中心-中国CPI月率报告

返回:

  - dataframe.DataFrame: 中国CPI月率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_cpi\_mom](https://datacenter.jin10.com/reportType/dc_chinese_cpi_mom)

[源码](../economic/macro_china.go)

<a id="macrochinacpiyearly"></a>

## MacroChinaCPIYearly

```go
func MacroChinaCPIYearly() (dataframe.DataFrame, error)
```

MacroChinaCPIYearly 金十数据中心-中国CPI年率报告

返回:

  - dataframe.DataFrame: 中国CPI年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_cpi\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_cpi_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinacentralbankbalance"></a>

## MacroChinaCentralBankBalance

```go
func MacroChinaCentralBankBalance() (dataframe.DataFrame, error)
```

MacroChinaCentralBankBalance 获取央行货币当局资产负债 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#fininfo-8-0-31-2](https://finance.sina.com.cn/mac/#fininfo-8-0-31-2)

[源码](../economic/macro_china_part5.go)

<a id="macrochinacommoditypriceindex"></a>

## MacroChinaCommodityPriceIndex

```go
func MacroChinaCommodityPriceIndex() (dataframe.DataFrame, error)
```

MacroChinaCommodityPriceIndex 大宗商品价格指数

返回:

  - dataframe.DataFrame: 大宗商品价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00662542.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00662542.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinaconstructionindex"></a>

## MacroChinaConstructionIndex

```go
func MacroChinaConstructionIndex() (dataframe.DataFrame, error)
```

MacroChinaConstructionIndex 建材指数

返回:

  - dataframe.DataFrame: 建材指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00662541.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00662541.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinaconstructionpriceindex"></a>

## MacroChinaConstructionPriceIndex

```go
func MacroChinaConstructionPriceIndex() (dataframe.DataFrame, error)
```

MacroChinaConstructionPriceIndex 建材价格指数

返回:

  - dataframe.DataFrame: 建材价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00237146.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00237146.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinaconsumergoodsretail"></a>

## MacroChinaConsumerGoodsRetail

```go
func MacroChinaConsumerGoodsRetail() (dataframe.DataFrame, error)
```

MacroChinaConsumerGoodsRetail 东方财富-社会消费品零售总额

返回:

  - dataframe.DataFrame: 社会消费品零售总额
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/xfp.html](https://data.eastmoney.com/cjsj/xfp.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinacxpmiyearly"></a>

## MacroChinaCxPMIYearly

```go
func MacroChinaCxPMIYearly() (dataframe.DataFrame, error)
```

MacroChinaCxPMIYearly 金十数据中心-中国财新制造业PMI终值报告

返回:

  - dataframe.DataFrame: 中国财新制造业PMI终值报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_caixin\_manufacturing\_pmi](https://datacenter.jin10.com/reportType/dc_chinese_caixin_manufacturing_pmi)

[源码](../economic/macro_china.go)

<a id="macrochinacxservicespmiyearly"></a>

## MacroChinaCxServicesPMIYearly

```go
func MacroChinaCxServicesPMIYearly() (dataframe.DataFrame, error)
```

MacroChinaCxServicesPMIYearly 金十数据中心-中国财新服务业PMI报告

返回:

  - dataframe.DataFrame: 中国财新服务业PMI报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_caixin\_services\_pmi](https://datacenter.jin10.com/reportType/dc_chinese_caixin_services_pmi)

[源码](../economic/macro_china.go)

<a id="macrochinaczsr"></a>

## MacroChinaCzsr

```go
func MacroChinaCzsr() (dataframe.DataFrame, error)
```

MacroChinaCzsr 东方财富-财政收入

返回:

  - dataframe.DataFrame: 财政收入
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/czsr.html](https://data.eastmoney.com/cjsj/czsr.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinadailyenergy"></a>

## MacroChinaDailyEnergy

```go
func MacroChinaDailyEnergy() (dataframe.DataFrame, error)
```

MacroChinaDailyEnergy 金十数据-日度能源数据

返回:

  - dataframe.DataFrame: 日度能源数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/](https://datacenter.jin10.com/)

[源码](../economic/macro_china.go)

<a id="macrochinaenergyindex"></a>

## MacroChinaEnergyIndex

```go
func MacroChinaEnergyIndex() (dataframe.DataFrame, error)
```

MacroChinaEnergyIndex 能源指数

返回:

  - dataframe.DataFrame: 能源指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00662534.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00662534.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinaenterpriseboomindex"></a>

## MacroChinaEnterpriseBoomIndex

```go
func MacroChinaEnterpriseBoomIndex() (dataframe.DataFrame, error)
```

MacroChinaEnterpriseBoomIndex 中国-企业景气及企业家信心指数

返回:

  - dataframe.DataFrame: 企业景气及企业家信心指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/qyjqzs.html](https://data.eastmoney.com/cjsj/qyjqzs.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinaexportsyoy"></a>

## MacroChinaExportsYoY

```go
func MacroChinaExportsYoY() (dataframe.DataFrame, error)
```

MacroChinaExportsYoY 金十数据中心-中国以美元计算出口年率报告

返回:

  - dataframe.DataFrame: 中国以美元计算出口年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_exports\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_exports_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinafdi"></a>

## MacroChinaFDI

```go
func MacroChinaFDI() (dataframe.DataFrame, error)
```

MacroChinaFDI 东方财富-经济数据一览-中国-外商直接投资数据

返回:

  - dataframe.DataFrame: 外商直接投资数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/fdi.html](https://data.eastmoney.com/cjsj/fdi.html)

[源码](../economic/macro_china.go)

<a id="macrochinaforeignexchangegold"></a>

## MacroChinaForeignExchangeGold

```go
func MacroChinaForeignExchangeGold() (dataframe.DataFrame, error)
```

MacroChinaForeignExchangeGold 获取央行黄金和外汇储备 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#fininfo-5-0-31-2](https://finance.sina.com.cn/mac/#fininfo-5-0-31-2)

[源码](../economic/macro_china_part5.go)

<a id="macrochinafreightindex"></a>

## MacroChinaFreightIndex

```go
func MacroChinaFreightIndex() (dataframe.DataFrame, error)
```

MacroChinaFreightIndex 获取航贸运价指数 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-22-0-31-2](https://finance.sina.com.cn/mac/#industry-22-0-31-2)

[源码](../economic/macro_china_part5.go)

<a id="macrochinafxgold"></a>

## MacroChinaFxGold

```go
func MacroChinaFxGold() (dataframe.DataFrame, error)
```

MacroChinaFxGold 东方财富-外汇和黄金储备

返回:

  - dataframe.DataFrame: 外汇和黄金储备
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hjwh.html](https://data.eastmoney.com/cjsj/hjwh.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinafxreservesyearly"></a>

## MacroChinaFxReservesYearly

```go
func MacroChinaFxReservesYearly() (dataframe.DataFrame, error)
```

MacroChinaFxReservesYearly 金十数据中心-中国外汇储备报告

返回:

  - dataframe.DataFrame: 中国外汇储备报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_fx\_reserves](https://datacenter.jin10.com/reportType/dc_chinese_fx_reserves)

[源码](../economic/macro_china.go)

<a id="macrochinagdp"></a>

## MacroChinaGDP

```go
func MacroChinaGDP() (dataframe.DataFrame, error)
```

MacroChinaGDP 东方财富-中国国内生产总值

返回:

  - dataframe.DataFrame: 中国国内生产总值
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/gdp.html](https://data.eastmoney.com/cjsj/gdp.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinagdpyearly"></a>

## MacroChinaGDPYearly

```go
func MacroChinaGDPYearly() (dataframe.DataFrame, error)
```

MacroChinaGDPYearly 金十数据中心-中国GDP年率报告

返回:

  - dataframe.DataFrame: 中国GDP年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_gdp\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_gdp_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinagdzctz"></a>

## MacroChinaGdzctz

```go
func MacroChinaGdzctz() (dataframe.DataFrame, error)
```

MacroChinaGdzctz 东方财富-中国城镇固定资产投资

返回:

  - dataframe.DataFrame: 中国城镇固定资产投资
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/gdzctz.html](https://data.eastmoney.com/cjsj/gdzctz.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinagyzjz"></a>

## MacroChinaGyzjz

```go
func MacroChinaGyzjz() (dataframe.DataFrame, error)
```

MacroChinaGyzjz 东方财富-工业增加值增长

返回:

  - dataframe.DataFrame: 工业增加值增长
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/gyzjz.html](https://data.eastmoney.com/cjsj/gyzjz.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinahkbuildingamount"></a>

## MacroChinaHKBuildingAmount

```go
func MacroChinaHKBuildingAmount() (dataframe.DataFrame, error)
```

MacroChinaHKBuildingAmount 东方财富-经济数据一览-中国香港-香港楼宇买卖合约成交金额

返回:

  - dataframe.DataFrame: 香港楼宇买卖合约成交金额数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_6.html](https://data.eastmoney.com/cjsj/foreign_8_6.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkbuildingvolume"></a>

## MacroChinaHKBuildingVolume

```go
func MacroChinaHKBuildingVolume() (dataframe.DataFrame, error)
```

MacroChinaHKBuildingVolume 东方财富-经济数据一览-中国香港-香港楼宇买卖合约数量

返回:

  - dataframe.DataFrame: 香港楼宇买卖合约数量数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_5.html](https://data.eastmoney.com/cjsj/foreign_8_5.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkcpi"></a>

## MacroChinaHKCPI

```go
func MacroChinaHKCPI() (dataframe.DataFrame, error)
```

MacroChinaHKCPI 东方财富-经济数据一览-中国香港-消费者物价指数

返回:

  - dataframe.DataFrame: 消费者物价指数数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_0.html](https://data.eastmoney.com/cjsj/foreign_8_0.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkcpiratio"></a>

## MacroChinaHKCPIRatio

```go
func MacroChinaHKCPIRatio() (dataframe.DataFrame, error)
```

MacroChinaHKCPIRatio 东方财富-经济数据一览-中国香港-消费者物价指数年率

返回:

  - dataframe.DataFrame: 消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_1.html](https://data.eastmoney.com/cjsj/foreign_8_1.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkcore"></a>

## MacroChinaHKCore

```go
func MacroChinaHKCore(symbol string) (dataframe.DataFrame, error)
```

MacroChinaHKCore 东方财富-经济数据一览-中国香港-核心指标数据

参数:

  - symbol: 指标代码，默认为 "EMG00341602"

返回:

  - dataframe.DataFrame: 指定指标的经济数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_0.html](https://data.eastmoney.com/cjsj/foreign_8_0.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkgbp"></a>

## MacroChinaHKGBP

```go
func MacroChinaHKGBP() (dataframe.DataFrame, error)
```

MacroChinaHKGBP 东方财富-经济数据一览-中国香港-香港GDP

返回:

  - dataframe.DataFrame: 香港GDP数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_3.html](https://data.eastmoney.com/cjsj/foreign_8_3.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkgbpratio"></a>

## MacroChinaHKGBPRatio

```go
func MacroChinaHKGBPRatio() (dataframe.DataFrame, error)
```

MacroChinaHKGBPRatio 东方财富-经济数据一览-中国香港-香港GDP同比

返回:

  - dataframe.DataFrame: 香港GDP同比数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_4.html](https://data.eastmoney.com/cjsj/foreign_8_4.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkmarketinfo"></a>

## MacroChinaHKMarketInfo

```go
func MacroChinaHKMarketInfo() (dataframe.DataFrame, error)
```

MacroChinaHKMarketInfo 东方财富-沪港通资金流向

返回:

  - dataframe.DataFrame: 沪港通资金流向数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/hsgt/index.html](https://data.eastmoney.com/hsgt/index.html)

[源码](../economic/macro_china.go)

<a id="macrochinahkppi"></a>

## MacroChinaHKPPI

```go
func MacroChinaHKPPI() (dataframe.DataFrame, error)
```

MacroChinaHKPPI 东方财富-经济数据一览-中国香港-香港制造业PPI年率

返回:

  - dataframe.DataFrame: 香港制造业PPI年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_8.html](https://data.eastmoney.com/cjsj/foreign_8_8.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahkrateofunemployment"></a>

## MacroChinaHKRateOfUnemployment

```go
func MacroChinaHKRateOfUnemployment() (dataframe.DataFrame, error)
```

MacroChinaHKRateOfUnemployment 东方财富-经济数据一览-中国香港-失业率

返回:

  - dataframe.DataFrame: 失业率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_2.html](https://data.eastmoney.com/cjsj/foreign_8_2.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahktradediffratio"></a>

## MacroChinaHKTradeDiffRatio

```go
func MacroChinaHKTradeDiffRatio() (dataframe.DataFrame, error)
```

MacroChinaHKTradeDiffRatio 东方财富-经济数据一览-中国香港-香港商品贸易差额年率

返回:

  - dataframe.DataFrame: 香港商品贸易差额年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_8\_7.html](https://data.eastmoney.com/cjsj/foreign_8_7.html)

[源码](../economic/macro_china_hk.go)

<a id="macrochinahgjck"></a>

## MacroChinaHgjck

```go
func MacroChinaHgjck() (dataframe.DataFrame, error)
```

MacroChinaHgjck 东方财富-海关进出口增减情况一览表

返回:

  - dataframe.DataFrame: 海关进出口增减情况一览表
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hgjck.html](https://data.eastmoney.com/cjsj/hgjck.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinaimportsyoy"></a>

## MacroChinaImportsYoY

```go
func MacroChinaImportsYoY() (dataframe.DataFrame, error)
```

MacroChinaImportsYoY 金十数据中心-中国以美元计算进口年率报告

返回:

  - dataframe.DataFrame: 中国以美元计算进口年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_imports\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_imports_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinaindustrialproductionyoy"></a>

## MacroChinaIndustrialProductionYoY

```go
func MacroChinaIndustrialProductionYoY() (dataframe.DataFrame, error)
```

MacroChinaIndustrialProductionYoY 金十数据中心-中国规模以上工业增加值年率报告

返回:

  - dataframe.DataFrame: 中国规模以上工业增加值年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_industrial\_production\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_industrial_production_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinainsurance"></a>

## MacroChinaInsurance

```go
func MacroChinaInsurance() (dataframe.DataFrame, error)
```

MacroChinaInsurance 获取保险业经营情况 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#fininfo-19-0-31-3](https://finance.sina.com.cn/mac/#fininfo-19-0-31-3)

[源码](../economic/macro_china_part5.go)

<a id="macrochinainsuranceincome"></a>

## MacroChinaInsuranceIncome

```go
func MacroChinaInsuranceIncome() (dataframe.DataFrame, error)
```

MacroChinaInsuranceIncome 原保险保费收入

返回:

  - dataframe.DataFrame: 原保险保费收入
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMM00088870.html](https://data.eastmoney.com/cjsj/hyzs_list_EMM00088870.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinainternationaltourismfx"></a>

## MacroChinaInternationalTourismFx

```go
func MacroChinaInternationalTourismFx() (dataframe.DataFrame, error)
```

MacroChinaInternationalTourismFx 获取国际旅游外汇收入构成 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-15-0-31-3](https://finance.sina.com.cn/mac/#industry-15-0-31-3)

[源码](../economic/macro_china_part5.go)

<a id="macrochinalpiindex"></a>

## MacroChinaLPIIndex

```go
func MacroChinaLPIIndex() (dataframe.DataFrame, error)
```

MacroChinaLPIIndex 物流景气指数

返回:

  - dataframe.DataFrame: 物流景气指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00352262.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00352262.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinalpr"></a>

## MacroChinaLPR

```go
func MacroChinaLPR() (dataframe.DataFrame, error)
```

MacroChinaLPR LPR品种详细数据

返回:

  - dataframe.DataFrame: LPR品种详细数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/globalRateLPR.html](https://data.eastmoney.com/cjsj/globalRateLPR.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinam2yearly"></a>

## MacroChinaM2Yearly

```go
func MacroChinaM2Yearly() (dataframe.DataFrame, error)
```

MacroChinaM2Yearly 金十数据中心-中国M2货币供应年率报告

返回:

  - dataframe.DataFrame: 中国M2货币供应年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_m2\_money\_supply\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_m2_money_supply_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinamarketmarginsh"></a>

## MacroChinaMarketMarginSH

```go
func MacroChinaMarketMarginSH() (dataframe.DataFrame, error)
```

MacroChinaMarketMarginSH 上海融资融券数据

返回:

  - dataframe.DataFrame: 上海融资融券数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/](https://datacenter.jin10.com/)

[源码](../economic/macro_china.go)

<a id="macrochinamarketmarginsz"></a>

## MacroChinaMarketMarginSZ

```go
func MacroChinaMarketMarginSZ() (dataframe.DataFrame, error)
```

MacroChinaMarketMarginSZ 深圳融资融券数据

返回:

  - dataframe.DataFrame: 深圳融资融券数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/](https://datacenter.jin10.com/)

[源码](../economic/macro_china.go)

<a id="macrochinamobilenumber"></a>

## MacroChinaMobileNumber

```go
func MacroChinaMobileNumber() (dataframe.DataFrame, error)
```

MacroChinaMobileNumber 移动电话用户数

返回:

  - dataframe.DataFrame: 移动电话用户数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00009870.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00009870.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinamoneysupply"></a>

## MacroChinaMoneySupply

```go
func MacroChinaMoneySupply() (dataframe.DataFrame, error)
```

MacroChinaMoneySupply 东方财富-货币供应量

返回:

  - dataframe.DataFrame: 货币供应量
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hbgyl.html](https://data.eastmoney.com/cjsj/hbgyl.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinanbsnation"></a>

## MacroChinaNBSNation

```go
func MacroChinaNBSNation(kind, path, period string) (dataframe.DataFrame, error)
```

MacroChinaNBSNation 国家统计局全国数据通用接口

参数:

  - kind: 数据类别，可选值: "月度数据", "季度数据", "年度数据"
  - path: 数据路径，使用 ">" 分隔，如 "工业 > 工业分大类行业出口交货值(2018-至今) > 废弃资源综合利用业"
  - period: 时间区间，如 "LAST10", "2016-2023", "2016-" 等

返回:

  - dataframe.DataFrame: 国家统计局统计数据
  - error: 错误信息

数据源: [https://data.stats.gov.cn/easyquery.htm](https://data.stats.gov.cn/easyquery.htm)

[源码](../economic/macro_china_nbs.go)

<a id="macrochinanbsregion"></a>

## MacroChinaNBSRegion

```go
func MacroChinaNBSRegion(kind, path, indicator, region, period string) (dataframe.DataFrame, error)
```

MacroChinaNBSRegion 国家统计局地区数据通用接口

参数:

  - kind: 数据类别，可选值: "分省月度数据", "分省季度数据", "分省年度数据", "主要城市月度价格", "主要城市年度数据", "港澳台月度数据", "港澳台年度数据"
  - path: 数据路径，使用 ">" 分隔
  - indicator: 指定指标（当 region 不为空时可为空）
  - region: 指定地区（当 indicator 不为空时可为空）
  - period: 时间区间

返回:

  - dataframe.DataFrame: 国家统计局统计数据
  - error: 错误信息

数据源: [https://data.stats.gov.cn/easyquery.htm](https://data.stats.gov.cn/easyquery.htm)

[源码](../economic/macro_china_nbs.go)

<a id="macrochinanationaltaxreceipts"></a>

## MacroChinaNationalTaxReceipts

```go
func MacroChinaNationalTaxReceipts() (dataframe.DataFrame, error)
```

MacroChinaNationalTaxReceipts 中国-全国税收收入

返回:

  - dataframe.DataFrame: 全国税收收入
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/qgsssr.html](https://data.eastmoney.com/cjsj/qgsssr.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinanewfinancialcredit"></a>

## MacroChinaNewFinancialCredit

```go
func MacroChinaNewFinancialCredit() (dataframe.DataFrame, error)
```

MacroChinaNewFinancialCredit 中国-新增信贷数据

返回:

  - dataframe.DataFrame: 新增信贷数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/xzxd.html](https://data.eastmoney.com/cjsj/xzxd.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinanewhouseprice"></a>

## MacroChinaNewHousePrice

```go
func MacroChinaNewHousePrice(cityFirst, citySecond string) (dataframe.DataFrame, error)
```

MacroChinaNewHousePrice 中国-新房价指数

参数:

  - cityFirst: 第一个城市
  - citySecond: 第二个城市

返回:

  - dataframe.DataFrame: 新房价指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/newhouse.html](https://data.eastmoney.com/cjsj/newhouse.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinanonmanpmi"></a>

## MacroChinaNonManPMI

```go
func MacroChinaNonManPMI() (dataframe.DataFrame, error)
```

MacroChinaNonManPMI 金十数据中心-中国官方非制造业PMI报告

返回:

  - dataframe.DataFrame: 中国官方非制造业PMI报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_non\_manufacturing\_pmi](https://datacenter.jin10.com/reportType/dc_chinese_non_manufacturing_pmi)

[源码](../economic/macro_china.go)

<a id="macrochinapmi"></a>

## MacroChinaPMI

```go
func MacroChinaPMI() (dataframe.DataFrame, error)
```

MacroChinaPMI 东方财富-中国采购经理人指数

返回:

  - dataframe.DataFrame: 中国采购经理人指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/pmi.html](https://data.eastmoney.com/cjsj/pmi.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinapmiyearly"></a>

## MacroChinaPMIYearly

```go
func MacroChinaPMIYearly() (dataframe.DataFrame, error)
```

MacroChinaPMIYearly 金十数据中心-中国官方制造业PMI报告

返回:

  - dataframe.DataFrame: 中国官方制造业PMI报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_manufacturing\_pmi](https://datacenter.jin10.com/reportType/dc_chinese_manufacturing_pmi)

[源码](../economic/macro_china.go)

<a id="macrochinappi"></a>

## MacroChinaPPI

```go
func MacroChinaPPI() (dataframe.DataFrame, error)
```

MacroChinaPPI 东方财富-中国工业品出厂价格指数

返回:

  - dataframe.DataFrame: 中国工业品出厂价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/ppi.html](https://data.eastmoney.com/cjsj/ppi.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinappiyearly"></a>

## MacroChinaPPIYearly

```go
func MacroChinaPPIYearly() (dataframe.DataFrame, error)
```

MacroChinaPPIYearly 金十数据中心-中国PPI年率报告

返回:

  - dataframe.DataFrame: 中国PPI年率报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_ppi\_yoy](https://datacenter.jin10.com/reportType/dc_chinese_ppi_yoy)

[源码](../economic/macro_china.go)

<a id="macrochinapassengerloadfactor"></a>

## MacroChinaPassengerLoadFactor

```go
func MacroChinaPassengerLoadFactor() (dataframe.DataFrame, error)
```

MacroChinaPassengerLoadFactor 获取民航客座率及载运率 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-20-0-31-1](https://finance.sina.com.cn/mac/#industry-20-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinapostaltelecommunicational"></a>

## MacroChinaPostalTelecommunicational

```go
func MacroChinaPostalTelecommunicational() (dataframe.DataFrame, error)
```

MacroChinaPostalTelecommunicational 获取邮电业务基本情况 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-11-0-31-1](https://finance.sina.com.cn/mac/#industry-11-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinaqyspjg"></a>

## MacroChinaQyspjg

```go
func MacroChinaQyspjg() (dataframe.DataFrame, error)
```

MacroChinaQyspjg 东方财富-经济数据一览-中国-企业商品价格指数

返回:

  - dataframe.DataFrame: 企业商品价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/qyspjg.html](https://data.eastmoney.com/cjsj/qyspjg.html)

[源码](../economic/macro_china.go)

<a id="macrochinarmb"></a>

## MacroChinaRMB

```go
func MacroChinaRMB() (dataframe.DataFrame, error)
```

MacroChinaRMB 人民币汇率中间价

返回:

  - dataframe.DataFrame: 人民币汇率中间价
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_rmb\_data](https://datacenter.jin10.com/reportType/dc_rmb_data)

[源码](../economic/macro_china.go)

<a id="macrochinarealestate"></a>

## MacroChinaRealEstate

```go
func MacroChinaRealEstate() (dataframe.DataFrame, error)
```

MacroChinaRealEstate 获取国房景气指数 数据源: 东方财富 [https://data.eastmoney.com/cjsj/hyzs\_list\_EMM00121987.html](https://data.eastmoney.com/cjsj/hyzs_list_EMM00121987.html)

[源码](../economic/macro_china_part5.go)

<a id="macrochinareserverequirementratio"></a>

## MacroChinaReserveRequirementRatio

```go
func MacroChinaReserveRequirementRatio() (dataframe.DataFrame, error)
```

MacroChinaReserveRequirementRatio 存款准备金率

返回:

  - dataframe.DataFrame: 存款准备金率
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/ckzbj.html](https://data.eastmoney.com/cjsj/ckzbj.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinaretailpriceindex"></a>

## MacroChinaRetailPriceIndex

```go
func MacroChinaRetailPriceIndex() (dataframe.DataFrame, error)
```

MacroChinaRetailPriceIndex 获取商品零售价格指数 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#price-12-0-31-1](https://finance.sina.com.cn/mac/#price-12-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinashiborall"></a>

## MacroChinaShiborAll

```go
func MacroChinaShiborAll() (dataframe.DataFrame, error)
```

MacroChinaShiborAll 上海银行同业拆借利率(SHIBOR)

返回:

  - dataframe.DataFrame: SHIBOR利率数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_shibor](https://datacenter.jin10.com/reportType/dc_shibor)

[源码](../economic/macro_china.go)

<a id="macrochinashrzgm"></a>

## MacroChinaShrzgm

```go
func MacroChinaShrzgm() (dataframe.DataFrame, error)
```

MacroChinaShrzgm 商务数据中心-国内贸易-社会融资规模增量统计

返回:

  - dataframe.DataFrame: 社会融资规模增量统计
  - error: 错误信息

数据源: [https://data.mofcom.gov.cn/gnmy/shrzgm.shtml](https://data.mofcom.gov.cn/gnmy/shrzgm.shtml)

[源码](../economic/macro_china.go)

<a id="macrochinasocietyelectricity"></a>

## MacroChinaSocietyElectricity

```go
func MacroChinaSocietyElectricity() (dataframe.DataFrame, error)
```

MacroChinaSocietyElectricity 获取全社会用电分类情况表 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-6-0-31-1](https://finance.sina.com.cn/mac/#industry-6-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinasocietytrafficvolume"></a>

## MacroChinaSocietyTrafficVolume

```go
func MacroChinaSocietyTrafficVolume() (dataframe.DataFrame, error)
```

MacroChinaSocietyTrafficVolume 获取全社会客货运输量 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#industry-10-0-31-1](https://finance.sina.com.cn/mac/#industry-10-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinastockmarketcap"></a>

## MacroChinaStockMarketCap

```go
func MacroChinaStockMarketCap() (dataframe.DataFrame, error)
```

MacroChinaStockMarketCap 东方财富-全国股票交易统计表

返回:

  - dataframe.DataFrame: 全国股票交易统计表
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/gpjytj.html](https://data.eastmoney.com/cjsj/gpjytj.html)

[源码](../economic/macro_china_part3.go)

<a id="macrochinasupplyofmoney"></a>

## MacroChinaSupplyOfMoney

```go
func MacroChinaSupplyOfMoney() (dataframe.DataFrame, error)
```

MacroChinaSupplyOfMoney 获取货币供应量 数据源: 新浪财经 [https://finance.sina.com.cn/mac/#fininfo-1-0-31-1](https://finance.sina.com.cn/mac/#fininfo-1-0-31-1)

[源码](../economic/macro_china_part5.go)

<a id="macrochinatradebalance"></a>

## MacroChinaTradeBalance

```go
func MacroChinaTradeBalance() (dataframe.DataFrame, error)
```

MacroChinaTradeBalance 金十数据中心-中国以美元计算贸易帐报告

返回:

  - dataframe.DataFrame: 中国以美元计算贸易帐报告
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_chinese\_trade\_balance](https://datacenter.jin10.com/reportType/dc_chinese_trade_balance)

[源码](../economic/macro_china.go)

<a id="macrochinaurbanunemployment"></a>

## MacroChinaUrbanUnemployment

```go
func MacroChinaUrbanUnemployment() (dataframe.DataFrame, error)
```

MacroChinaUrbanUnemployment 国家统计局-月度数据-城镇调查失业率

返回:

  - dataframe.DataFrame: 城镇调查失业率
  - error: 错误信息

数据源: [https://data.stats.gov.cn/easyquery.htm](https://data.stats.gov.cn/easyquery.htm)

[源码](../economic/macro_china.go)

<a id="macrochinavegetablebasket"></a>

## MacroChinaVegetableBasket

```go
func MacroChinaVegetableBasket() (dataframe.DataFrame, error)
```

MacroChinaVegetableBasket 菜篮子产品批发价格指数

返回:

  - dataframe.DataFrame: 菜篮子产品批发价格指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00009855.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00009855.html)

[源码](../economic/macro_china_part2.go)

<a id="macrochinawbck"></a>

## MacroChinaWbck

```go
func MacroChinaWbck() (dataframe.DataFrame, error)
```

MacroChinaWbck 东方财富-本外币存款

返回:

  - dataframe.DataFrame: 本外币存款
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/wbck.html](https://data.eastmoney.com/cjsj/wbck.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinawhxd"></a>

## MacroChinaWhxd

```go
func MacroChinaWhxd() (dataframe.DataFrame, error)
```

MacroChinaWhxd 东方财富-外汇贷款数据

返回:

  - dataframe.DataFrame: 外汇贷款数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/whxd.html](https://data.eastmoney.com/cjsj/whxd.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinaxfzxx"></a>

## MacroChinaXfzxx

```go
func MacroChinaXfzxx() (dataframe.DataFrame, error)
```

MacroChinaXfzxx 东方财富-消费者信心指数

返回:

  - dataframe.DataFrame: 消费者信心指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/xfzxx.html](https://data.eastmoney.com/cjsj/xfzxx.html)

[源码](../economic/macro_china_part4.go)

<a id="macrochinaywelectronicindex"></a>

## MacroChinaYwElectronicIndex

```go
func MacroChinaYwElectronicIndex() (dataframe.DataFrame, error)
```

MacroChinaYwElectronicIndex 义乌小商品指数-电子元器件

返回:

  - dataframe.DataFrame: 义乌小商品指数-电子元器件
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00055551.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00055551.html)

[源码](../economic/macro_china_part3.go)

<a id="macroconsgold"></a>

## MacroConsGold

```go
func MacroConsGold() (dataframe.DataFrame, error)
```

MacroConsGold 全球最大黄金ETF-SPDR Gold Trust持仓报告

数据区间从 20041118-至今

返回:

  - dataframe.DataFrame: 持仓报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_etf\_gold](https://datacenter.jin10.com/reportType/dc_etf_gold)

[源码](../economic/macro_constitute.go)

<a id="macroconsopecmonth"></a>

## MacroConsOpecMonth

```go
func MacroConsOpecMonth() (dataframe.DataFrame, error)
```

MacroConsOpecMonth 欧佩克报告-月度

数据区间从 20170118-至今 这里返回的具体索引日期的数据为上一个月的数据

返回:

  - dataframe.DataFrame: 欧佩克报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_opec\_report](https://datacenter.jin10.com/reportType/dc_opec_report)

[源码](../economic/macro_constitute.go)

<a id="macroconsopecmonthwithlimit"></a>

## MacroConsOpecMonthWithLimit

```go
func MacroConsOpecMonthWithLimit(limit int) (dataframe.DataFrame, error)
```

MacroConsOpecMonthWithLimit 欧佩克报告-月度（限制获取数量）

由于数据量较大，提供限制获取数量的版本

参数:

  - limit: 最多获取的月份数量，0表示全部

返回:

  - dataframe.DataFrame: 欧佩克报告数据
  - error: 错误信息

[源码](../economic/macro_constitute.go)

<a id="macroconssilver"></a>

## MacroConsSilver

```go
func MacroConsSilver() (dataframe.DataFrame, error)
```

MacroConsSilver 全球最大白银ETF-iShares Silver Trust持仓报告

数据区间从 20041118-至今

返回:

  - dataframe.DataFrame: 持仓报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_etf\_sliver](https://datacenter.jin10.com/reportType/dc_etf_sliver)

[源码](../economic/macro_constitute.go)

<a id="macroeurocpimom"></a>

## MacroEuroCPIMoM

```go
func MacroEuroCPIMoM() (dataframe.DataFrame, error)
```

MacroEuroCPIMoM 金十数据中心-欧元区CPI月率报告

返回:

  - dataframe.DataFrame: 欧元区CPI月率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_cpi\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_cpi_mom)

[源码](../economic/macro_euro.go)

<a id="macroeurocpiyoy"></a>

## MacroEuroCPIYoY

```go
func MacroEuroCPIYoY() (dataframe.DataFrame, error)
```

MacroEuroCPIYoY 金十数据中心-欧元区CPI年率报告

返回:

  - dataframe.DataFrame: 欧元区CPI年率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_cpi\_yoy](https://datacenter.jin10.com/reportType/dc_eurozone_cpi_yoy)

[源码](../economic/macro_euro.go)

<a id="macroeurocurrentaccountmom"></a>

## MacroEuroCurrentAccountMoM

```go
func MacroEuroCurrentAccountMoM() (dataframe.DataFrame, error)
```

MacroEuroCurrentAccountMoM 金十数据中心-欧元区经常帐报告

返回:

  - dataframe.DataFrame: 欧元区经常帐报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_current\_account\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_current_account_mom)

[源码](../economic/macro_euro.go)

<a id="macroeuroemploymentchangeqoq"></a>

## MacroEuroEmploymentChangeQoQ

```go
func MacroEuroEmploymentChangeQoQ() (dataframe.DataFrame, error)
```

MacroEuroEmploymentChangeQoQ 金十数据中心-欧元区季调后就业人数季率报告

返回:

  - dataframe.DataFrame: 欧元区季调后就业人数季率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_employment\_change\_qoq](https://datacenter.jin10.com/reportType/dc_eurozone_employment_change_qoq)

[源码](../economic/macro_euro.go)

<a id="macroeurogdpyoy"></a>

## MacroEuroGDPYoY

```go
func MacroEuroGDPYoY() (dataframe.DataFrame, error)
```

MacroEuroGDPYoY 金十数据中心-欧元区季度GDP年率报告

返回:

  - dataframe.DataFrame: 欧元区季度GDP年率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_gdp\_yoy](https://datacenter.jin10.com/reportType/dc_eurozone_gdp_yoy)

[源码](../economic/macro_euro.go)

<a id="macroeuroindustrialproductionmom"></a>

## MacroEuroIndustrialProductionMoM

```go
func MacroEuroIndustrialProductionMoM() (dataframe.DataFrame, error)
```

MacroEuroIndustrialProductionMoM 金十数据中心-欧元区工业产出月率报告

返回:

  - dataframe.DataFrame: 欧元区工业产出月率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_industrial\_production\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_industrial_production_mom)

[源码](../economic/macro_euro.go)

<a id="macroeurolmeholding"></a>

## MacroEuroLMEHolding

```go
func MacroEuroLMEHolding() (dataframe.DataFrame, error)
```

MacroEuroLMEHolding 金十数据中心-伦敦金属交易所(LME)-持仓报告

返回:

  - dataframe.DataFrame: LME持仓报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_lme\_traders\_report](https://datacenter.jin10.com/reportType/dc_lme_traders_report)

[源码](../economic/macro_euro.go)

<a id="macroeurolmestock"></a>

## MacroEuroLMEStock

```go
func MacroEuroLMEStock() (dataframe.DataFrame, error)
```

MacroEuroLMEStock 金十数据中心-伦敦金属交易所(LME)-库存报告

返回:

  - dataframe.DataFrame: LME库存报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_lme\_report](https://datacenter.jin10.com/reportType/dc_lme_report)

[源码](../economic/macro_euro.go)

<a id="macroeuromanufacturingpmi"></a>

## MacroEuroManufacturingPMI

```go
func MacroEuroManufacturingPMI() (dataframe.DataFrame, error)
```

MacroEuroManufacturingPMI 金十数据中心-欧元区制造业PMI初值报告

返回:

  - dataframe.DataFrame: 欧元区制造业PMI初值报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_manufacturing\_pmi](https://datacenter.jin10.com/reportType/dc_eurozone_manufacturing_pmi)

[源码](../economic/macro_euro.go)

<a id="macroeuroppimom"></a>

## MacroEuroPPIMoM

```go
func MacroEuroPPIMoM() (dataframe.DataFrame, error)
```

MacroEuroPPIMoM 金十数据中心-欧元区PPI月率报告

返回:

  - dataframe.DataFrame: 欧元区PPI月率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_ppi\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_ppi_mom)

[源码](../economic/macro_euro.go)

<a id="macroeuroretailsalesmom"></a>

## MacroEuroRetailSalesMoM

```go
func MacroEuroRetailSalesMoM() (dataframe.DataFrame, error)
```

MacroEuroRetailSalesMoM 金十数据中心-欧元区零售销售月率报告

返回:

  - dataframe.DataFrame: 欧元区零售销售月率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_retail\_sales\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_retail_sales_mom)

[源码](../economic/macro_euro.go)

<a id="macroeurosentixinvestorconfidence"></a>

## MacroEuroSentixInvestorConfidence

```go
func MacroEuroSentixInvestorConfidence() (dataframe.DataFrame, error)
```

MacroEuroSentixInvestorConfidence 金十数据中心-欧元区Sentix投资者信心指数报告

返回:

  - dataframe.DataFrame: 欧元区Sentix投资者信心指数报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_sentix\_investor\_confidence](https://datacenter.jin10.com/reportType/dc_eurozone_sentix_investor_confidence)

[源码](../economic/macro_euro.go)

<a id="macroeuroservicespmi"></a>

## MacroEuroServicesPMI

```go
func MacroEuroServicesPMI() (dataframe.DataFrame, error)
```

MacroEuroServicesPMI 金十数据中心-欧元区服务业PMI终值报告

返回:

  - dataframe.DataFrame: 欧元区服务业PMI终值报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_services\_pmi](https://datacenter.jin10.com/reportType/dc_eurozone_services_pmi)

[源码](../economic/macro_euro.go)

<a id="macroeurotradebalance"></a>

## MacroEuroTradeBalance

```go
func MacroEuroTradeBalance() (dataframe.DataFrame, error)
```

MacroEuroTradeBalance 金十数据中心-欧元区未季调贸易帐报告

返回:

  - dataframe.DataFrame: 欧元区未季调贸易帐报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_trade\_balance\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_trade_balance_mom)

[源码](../economic/macro_euro.go)

<a id="macroeurounemploymentratemom"></a>

## MacroEuroUnemploymentRateMoM

```go
func MacroEuroUnemploymentRateMoM() (dataframe.DataFrame, error)
```

MacroEuroUnemploymentRateMoM 金十数据中心-欧元区失业率报告

返回:

  - dataframe.DataFrame: 欧元区失业率报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_unemployment\_rate\_mom](https://datacenter.jin10.com/reportType/dc_eurozone_unemployment_rate_mom)

[源码](../economic/macro_euro.go)

<a id="macroeurozeweconomicsentiment"></a>

## MacroEuroZEWEconomicSentiment

```go
func MacroEuroZEWEconomicSentiment() (dataframe.DataFrame, error)
```

MacroEuroZEWEconomicSentiment 金十数据中心-欧元区ZEW经济景气指数报告

返回:

  - dataframe.DataFrame: 欧元区ZEW经济景气指数报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_eurozone\_zew\_economic\_sentiment](https://datacenter.jin10.com/reportType/dc_eurozone_zew_economic_sentiment)

[源码](../economic/macro_euro.go)

<a id="macrofxsentiment"></a>

## MacroFXSentiment

```go
func MacroFXSentiment(startDate, endDate string) (dataframe.DataFrame, error)
```

MacroFXSentiment 金十数据-外汇-投机情绪报告

外汇投机情绪报告显示当前市场多空仓位比例，数据由8家交易平台提供

参数:

  - startDate: 开始日期，格式"20221011"
  - endDate: 结束日期，格式"20221017"

返回:

  - dataframe.DataFrame: 投机情绪报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_ssi\_trends](https://datacenter.jin10.com/reportType/dc_ssi_trends)

[源码](../economic/macro_other.go)

<a id="macrogermanycpimonthly"></a>

## MacroGermanyCPIMonthly

```go
func MacroGermanyCPIMonthly() (dataframe.DataFrame, error)
```

MacroGermanyCPIMonthly 东方财富-经济数据-德国-消费者物价指数月率终值

返回:

  - dataframe.DataFrame: 消费者物价指数月率终值数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_1.html](https://data.eastmoney.com/cjsj/foreign_1_1.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanycpiyearly"></a>

## MacroGermanyCPIYearly

```go
func MacroGermanyCPIYearly() (dataframe.DataFrame, error)
```

MacroGermanyCPIYearly 东方财富-经济数据-德国-消费者物价指数年率终值

返回:

  - dataframe.DataFrame: 消费者物价指数年率终值数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_2.html](https://data.eastmoney.com/cjsj/foreign_1_2.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanycore"></a>

## MacroGermanyCore

```go
func MacroGermanyCore(symbol string) (dataframe.DataFrame, error)
```

MacroGermanyCore 东方财富-经济数据一览-德国-核心指标数据

参数:

  - symbol: 指标代码，默认为 "EMG00179154"

返回:

  - dataframe.DataFrame: 指定指标的经济数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_0.html](https://data.eastmoney.com/cjsj/foreign_1_0.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanygdp"></a>

## MacroGermanyGDP

```go
func MacroGermanyGDP() (dataframe.DataFrame, error)
```

MacroGermanyGDP 东方财富-经济数据-德国-GDP

返回:

  - dataframe.DataFrame: GDP数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_4.html](https://data.eastmoney.com/cjsj/foreign_1_4.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanyifo"></a>

## MacroGermanyIFO

```go
func MacroGermanyIFO() (dataframe.DataFrame, error)
```

MacroGermanyIFO 东方财富-经济数据-德国-IFO商业景气指数

返回:

  - dataframe.DataFrame: IFO商业景气指数数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_0.html](https://data.eastmoney.com/cjsj/foreign_1_0.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanyretailsalemonthly"></a>

## MacroGermanyRetailSaleMonthly

```go
func MacroGermanyRetailSaleMonthly() (dataframe.DataFrame, error)
```

MacroGermanyRetailSaleMonthly 东方财富-经济数据-德国-实际零售销售月率

返回:

  - dataframe.DataFrame: 实际零售销售月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_5.html](https://data.eastmoney.com/cjsj/foreign_1_5.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanyretailsaleyearly"></a>

## MacroGermanyRetailSaleYearly

```go
func MacroGermanyRetailSaleYearly() (dataframe.DataFrame, error)
```

MacroGermanyRetailSaleYearly 东方财富-经济数据-德国-实际零售销售年率

返回:

  - dataframe.DataFrame: 实际零售销售年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_6.html](https://data.eastmoney.com/cjsj/foreign_1_6.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanytradeadjusted"></a>

## MacroGermanyTradeAdjusted

```go
func MacroGermanyTradeAdjusted() (dataframe.DataFrame, error)
```

MacroGermanyTradeAdjusted 东方财富-经济数据-德国-贸易帐(季调后)

返回:

  - dataframe.DataFrame: 贸易帐(季调后)数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_3.html](https://data.eastmoney.com/cjsj/foreign_1_3.html)

[源码](../economic/macro_germany.go)

<a id="macrogermanyzew"></a>

## MacroGermanyZEW

```go
func MacroGermanyZEW() (dataframe.DataFrame, error)
```

MacroGermanyZEW 东方财富-经济数据-德国-ZEW经济景气指数

返回:

  - dataframe.DataFrame: ZEW经济景气指数数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_7.html](https://data.eastmoney.com/cjsj/foreign_1_7.html)

[源码](../economic/macro_germany.go)

<a id="macroinfows"></a>

## MacroInfoWS

```go
func MacroInfoWS(date string) (dataframe.DataFrame, error)
```

MacroInfoWS 华尔街见闻-日历-宏观

参数:

  - date: 日期，格式为 YYYYMMDD，如 "20240514"

返回:

  - dataframe.DataFrame: 宏观日历数据
  - error: 错误信息

数据源: [https://wallstreetcn.com/calendar](https://wallstreetcn.com/calendar)

[源码](../economic/macro_info_ws.go)

<a id="macrojapanbankrate"></a>

## MacroJapanBankRate

```go
func MacroJapanBankRate() (dataframe.DataFrame, error)
```

MacroJapanBankRate 东方财富-经济数据-日本-央行公布利率决议

返回:

  - dataframe.DataFrame: 央行公布利率决议数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_3\_0.html](https://data.eastmoney.com/cjsj/foreign_3_0.html)

[源码](../economic/macro_japan.go)

<a id="macrojapancpiyearly"></a>

## MacroJapanCPIYearly

```go
func MacroJapanCPIYearly() (dataframe.DataFrame, error)
```

MacroJapanCPIYearly 东方财富-经济数据-日本-全国消费者物价指数年率

返回:

  - dataframe.DataFrame: 全国消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_3\_1.html](https://data.eastmoney.com/cjsj/foreign_3_1.html)

[源码](../economic/macro_japan.go)

<a id="macrojapancore"></a>

## MacroJapanCore

```go
func MacroJapanCore(symbol string) (dataframe.DataFrame, error)
```

MacroJapanCore 东方财富-经济数据一览-日本-核心指标数据

参数:

  - symbol: 指标代码，默认为 "EMG00341602"

返回:

  - dataframe.DataFrame: 指定指标的经济数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_0.html](https://data.eastmoney.com/cjsj/foreign_1_0.html)

[源码](../economic/macro_japan.go)

<a id="macrojapancorecpiyearly"></a>

## MacroJapanCoreCPIYearly

```go
func MacroJapanCoreCPIYearly() (dataframe.DataFrame, error)
```

MacroJapanCoreCPIYearly 东方财富-经济数据-日本-全国核心消费者物价指数年率

返回:

  - dataframe.DataFrame: 全国核心消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_2\_2.html](https://data.eastmoney.com/cjsj/foreign_2_2.html)

[源码](../economic/macro_japan.go)

<a id="macrojapanheadindicator"></a>

## MacroJapanHeadIndicator

```go
func MacroJapanHeadIndicator() (dataframe.DataFrame, error)
```

MacroJapanHeadIndicator 东方财富-经济数据-日本-领先指标终值

返回:

  - dataframe.DataFrame: 领先指标终值数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_3\_4.html](https://data.eastmoney.com/cjsj/foreign_3_4.html)

[源码](../economic/macro_japan.go)

<a id="macrojapanunemploymentrate"></a>

## MacroJapanUnemploymentRate

```go
func MacroJapanUnemploymentRate() (dataframe.DataFrame, error)
```

MacroJapanUnemploymentRate 东方财富-经济数据-日本-失业率

返回:

  - dataframe.DataFrame: 失业率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_2\_3.html](https://data.eastmoney.com/cjsj/foreign_2_3.html)

[源码](../economic/macro_japan.go)

<a id="macrormbdeposit"></a>

## MacroRMBDeposit

```go
func MacroRMBDeposit() (dataframe.DataFrame, error)
```

MacroRMBDeposit 同花顺-数据中心-宏观数据-人民币存款余额

返回:

  - dataframe.DataFrame: 人民币存款余额数据
  - error: 错误信息

数据源: [https://data.10jqka.com.cn/macro/rmb/](https://data.10jqka.com.cn/macro/rmb/)

[源码](../economic/macro_finance_ths.go)

<a id="macrormbloan"></a>

## MacroRMBLoan

```go
func MacroRMBLoan() (dataframe.DataFrame, error)
```

MacroRMBLoan 同花顺-数据中心-宏观数据-新增人民币贷款

返回:

  - dataframe.DataFrame: 新增人民币贷款数据
  - error: 错误信息

数据源: [https://data.10jqka.com.cn/macro/loan/](https://data.10jqka.com.cn/macro/loan/)

[源码](../economic/macro_finance_ths.go)

<a id="macroshippingbci"></a>

## MacroShippingBCI

```go
func MacroShippingBCI() (dataframe.DataFrame, error)
```

MacroShippingBCI 海岬型运费指数(BCI)

返回:

  - dataframe.DataFrame: 海岬型运费指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107666.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107666.html)

[源码](../economic/macro_china_part3.go)

<a id="macroshippingbcti"></a>

## MacroShippingBCTI

```go
func MacroShippingBCTI() (dataframe.DataFrame, error)
```

MacroShippingBCTI 成品油运输指数(BCTI)

返回:

  - dataframe.DataFrame: 成品油运输指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107669.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107669.html)

[源码](../economic/macro_china_part3.go)

<a id="macroshippingbdi"></a>

## MacroShippingBDI

```go
func MacroShippingBDI() (dataframe.DataFrame, error)
```

MacroShippingBDI 波罗的海干散货指数(BDI)

返回:

  - dataframe.DataFrame: 波罗的海干散货指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107664.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107664.html)

[源码](../economic/macro_china_part3.go)

<a id="macroshippingbpi"></a>

## MacroShippingBPI

```go
func MacroShippingBPI() (dataframe.DataFrame, error)
```

MacroShippingBPI 巴拿马型运费指数(BPI)

返回:

  - dataframe.DataFrame: 巴拿马型运费指数
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/hyzs\_list\_EMI00107665.html](https://data.eastmoney.com/cjsj/hyzs_list_EMI00107665.html)

[源码](../economic/macro_china_part3.go)

<a id="macrostockfinance"></a>

## MacroStockFinance

```go
func MacroStockFinance() (dataframe.DataFrame, error)
```

MacroStockFinance 同花顺-数据中心-宏观数据-股票筹资

返回:

  - dataframe.DataFrame: 股票筹资数据
  - error: 错误信息

数据源: [https://data.10jqka.com.cn/macro/finance/](https://data.10jqka.com.cn/macro/finance/)

[源码](../economic/macro_finance_ths.go)

<a id="macroswissbankrate"></a>

## MacroSwissBankRate

```go
func MacroSwissBankRate() (dataframe.DataFrame, error)
```

MacroSwissBankRate 东方财富-经济数据-瑞士-央行公布利率决议

返回:

  - dataframe.DataFrame: 央行公布利率决议数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_5.html](http://data.eastmoney.com/cjsj/foreign_2_5.html)

[源码](../economic/macro_swiss.go)

<a id="macroswisscpiyearly"></a>

## MacroSwissCPIYearly

```go
func MacroSwissCPIYearly() (dataframe.DataFrame, error)
```

MacroSwissCPIYearly 东方财富-经济数据-瑞士-消费者物价指数年率

返回:

  - dataframe.DataFrame: 消费者物价指数年率数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_2.html](http://data.eastmoney.com/cjsj/foreign_2_2.html)

[源码](../economic/macro_swiss.go)

<a id="macroswisscore"></a>

## MacroSwissCore

```go
func MacroSwissCore(symbol string) (dataframe.DataFrame, error)
```

MacroSwissCore 东方财富-经济数据一览-瑞士-核心指标数据

参数:

  - symbol: 指标代码，默认为 "EMG00341602"

返回:

  - dataframe.DataFrame: 指定指标的经济数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_1\_0.html](https://data.eastmoney.com/cjsj/foreign_1_0.html)

[源码](../economic/macro_swiss.go)

<a id="macroswissgdpquarterly"></a>

## MacroSwissGDPQuarterly

```go
func MacroSwissGDPQuarterly() (dataframe.DataFrame, error)
```

MacroSwissGDPQuarterly 东方财富-经济数据-瑞士-GDP季率

返回:

  - dataframe.DataFrame: GDP季率数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_3.html](http://data.eastmoney.com/cjsj/foreign_2_3.html)

[源码](../economic/macro_swiss.go)

<a id="macroswissgdpyearly"></a>

## MacroSwissGDPYearly

```go
func MacroSwissGDPYearly() (dataframe.DataFrame, error)
```

MacroSwissGDPYearly 东方财富-经济数据-瑞士-GDP年率

返回:

  - dataframe.DataFrame: GDP年率数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_4.html](http://data.eastmoney.com/cjsj/foreign_2_4.html)

[源码](../economic/macro_swiss.go)

<a id="macroswisssvme"></a>

## MacroSwissSVME

```go
func MacroSwissSVME() (dataframe.DataFrame, error)
```

MacroSwissSVME 东方财富-经济数据-瑞士-SVME采购经理人指数

返回:

  - dataframe.DataFrame: SVME采购经理人指数数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_0.html](http://data.eastmoney.com/cjsj/foreign_2_0.html)

[源码](../economic/macro_swiss.go)

<a id="macroswisstrade"></a>

## MacroSwissTrade

```go
func MacroSwissTrade() (dataframe.DataFrame, error)
```

MacroSwissTrade 东方财富-经济数据-瑞士-贸易帐

返回:

  - dataframe.DataFrame: 贸易帐数据
  - error: 错误信息

数据源: [http://data.eastmoney.com/cjsj/foreign\_2\_1.html](http://data.eastmoney.com/cjsj/foreign_2_1.html)

[源码](../economic/macro_swiss.go)

<a id="macroukbankrate"></a>

## MacroUKBankRate

```go
func MacroUKBankRate() (dataframe.DataFrame, error)
```

MacroUKBankRate 东方财富-经济数据-英国-央行公布利率决议

返回:

  - dataframe.DataFrame: 央行公布利率决议数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_3.html](https://data.eastmoney.com/cjsj/foreign_4_3.html)

[源码](../economic/macro_uk.go)

<a id="macroukcpimonthly"></a>

## MacroUKCPIMonthly

```go
func MacroUKCPIMonthly() (dataframe.DataFrame, error)
```

MacroUKCPIMonthly 东方财富-经济数据-英国-消费者物价指数月率

返回:

  - dataframe.DataFrame: 消费者物价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_7.html](https://data.eastmoney.com/cjsj/foreign_4_7.html)

[源码](../economic/macro_uk.go)

<a id="macroukcpiyearly"></a>

## MacroUKCPIYearly

```go
func MacroUKCPIYearly() (dataframe.DataFrame, error)
```

MacroUKCPIYearly 东方财富-经济数据-英国-消费者物价指数年率

返回:

  - dataframe.DataFrame: 消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_6.html](https://data.eastmoney.com/cjsj/foreign_4_6.html)

[源码](../economic/macro_uk.go)

<a id="macroukcore"></a>

## MacroUKCore

```go
func MacroUKCore(symbol string) (dataframe.DataFrame, error)
```

MacroUKCore 东方财富-经济数据一览-英国-核心指标数据

参数:

  - symbol: 指标代码，默认为 "EMG00010348"

返回:

  - dataframe.DataFrame: 指定指标的经济数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_0.html](https://data.eastmoney.com/cjsj/foreign_4_0.html)

[源码](../economic/macro_uk.go)

<a id="macroukcorecpimonthly"></a>

## MacroUKCoreCPIMonthly

```go
func MacroUKCoreCPIMonthly() (dataframe.DataFrame, error)
```

MacroUKCoreCPIMonthly 东方财富-经济数据-英国-核心消费者物价指数月率

返回:

  - dataframe.DataFrame: 核心消费者物价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_5.html](https://data.eastmoney.com/cjsj/foreign_4_5.html)

[源码](../economic/macro_uk.go)

<a id="macroukcorecpiyearly"></a>

## MacroUKCoreCPIYearly

```go
func MacroUKCoreCPIYearly() (dataframe.DataFrame, error)
```

MacroUKCoreCPIYearly 东方财富-经济数据-英国-核心消费者物价指数年率

返回:

  - dataframe.DataFrame: 核心消费者物价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_4.html](https://data.eastmoney.com/cjsj/foreign_4_4.html)

[源码](../economic/macro_uk.go)

<a id="macroukgdpquarterly"></a>

## MacroUKGDPQuarterly

```go
func MacroUKGDPQuarterly() (dataframe.DataFrame, error)
```

MacroUKGDPQuarterly 东方财富-经济数据-英国-GDP季率初值

返回:

  - dataframe.DataFrame: GDP季率初值数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_12.html](https://data.eastmoney.com/cjsj/foreign_4_12.html)

[源码](../economic/macro_uk.go)

<a id="macroukgdpyearly"></a>

## MacroUKGDPYearly

```go
func MacroUKGDPYearly() (dataframe.DataFrame, error)
```

MacroUKGDPYearly 东方财富-经济数据-英国-GDP年率初值

返回:

  - dataframe.DataFrame: GDP年率初值数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_13.html](https://data.eastmoney.com/cjsj/foreign_4_13.html)

[源码](../economic/macro_uk.go)

<a id="macroukhalifaxmonthly"></a>

## MacroUKHalifaxMonthly

```go
func MacroUKHalifaxMonthly() (dataframe.DataFrame, error)
```

MacroUKHalifaxMonthly 东方财富-经济数据-英国-Halifax房价指数月率

返回:

  - dataframe.DataFrame: Halifax房价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_0.html](https://data.eastmoney.com/cjsj/foreign_4_0.html)

[源码](../economic/macro_uk.go)

<a id="macroukhalifaxyearly"></a>

## MacroUKHalifaxYearly

```go
func MacroUKHalifaxYearly() (dataframe.DataFrame, error)
```

MacroUKHalifaxYearly 东方财富-经济数据-英国-Halifax房价指数年率

返回:

  - dataframe.DataFrame: Halifax房价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_1.html](https://data.eastmoney.com/cjsj/foreign_4_1.html)

[源码](../economic/macro_uk.go)

<a id="macroukretailmonthly"></a>

## MacroUKRetailMonthly

```go
func MacroUKRetailMonthly() (dataframe.DataFrame, error)
```

MacroUKRetailMonthly 东方财富-经济数据-英国-零售销售月率

返回:

  - dataframe.DataFrame: 零售销售月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_8.html](https://data.eastmoney.com/cjsj/foreign_4_8.html)

[源码](../economic/macro_uk.go)

<a id="macroukretailyearly"></a>

## MacroUKRetailYearly

```go
func MacroUKRetailYearly() (dataframe.DataFrame, error)
```

MacroUKRetailYearly 东方财富-经济数据-英国-零售销售年率

返回:

  - dataframe.DataFrame: 零售销售年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_9.html](https://data.eastmoney.com/cjsj/foreign_4_9.html)

[源码](../economic/macro_uk.go)

<a id="macroukrightmovemonthly"></a>

## MacroUKRightmoveMonthly

```go
func MacroUKRightmoveMonthly() (dataframe.DataFrame, error)
```

MacroUKRightmoveMonthly 东方财富-经济数据-英国-Rightmove房价指数月率

返回:

  - dataframe.DataFrame: Rightmove房价指数月率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_11.html](https://data.eastmoney.com/cjsj/foreign_4_11.html)

[源码](../economic/macro_uk.go)

<a id="macroukrightmoveyearly"></a>

## MacroUKRightmoveYearly

```go
func MacroUKRightmoveYearly() (dataframe.DataFrame, error)
```

MacroUKRightmoveYearly 东方财富-经济数据-英国-Rightmove房价指数年率

返回:

  - dataframe.DataFrame: Rightmove房价指数年率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_10.html](https://data.eastmoney.com/cjsj/foreign_4_10.html)

[源码](../economic/macro_uk.go)

<a id="macrouktrade"></a>

## MacroUKTrade

```go
func MacroUKTrade() (dataframe.DataFrame, error)
```

MacroUKTrade 东方财富-经济数据-英国-贸易帐

返回:

  - dataframe.DataFrame: 贸易帐数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_2.html](https://data.eastmoney.com/cjsj/foreign_4_2.html)

[源码](../economic/macro_uk.go)

<a id="macroukunemploymentrate"></a>

## MacroUKUnemploymentRate

```go
func MacroUKUnemploymentRate() (dataframe.DataFrame, error)
```

MacroUKUnemploymentRate 东方财富-经济数据-英国-失业率

返回:

  - dataframe.DataFrame: 失业率数据
  - error: 错误信息

数据源: [https://data.eastmoney.com/cjsj/foreign\_4\_14.html](https://data.eastmoney.com/cjsj/foreign_4_14.html)

[源码](../economic/macro_uk.go)

<a id="macrousaadpemployment"></a>

## MacroUsaAdpEmployment

```go
func MacroUsaAdpEmployment() ([]MacroEconomicItem, error)
```

MacroUsaAdpEmployment 美国ADP就业人数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_adp\_employment](https://datacenter.jin10.com/reportType/dc_usa_adp_employment)

[源码](../economic/macro_usa_em.go)

<a id="macrousaapicrudestock"></a>

## MacroUsaApiCrudeStock

```go
func MacroUsaApiCrudeStock() ([]MacroEconomicItem, error)
```

MacroUsaApiCrudeStock 美国API原油库存报告 [https://datacenter.jin10.com/reportType/dc\_usa\_api\_crude\_stock](https://datacenter.jin10.com/reportType/dc_usa_api_crude_stock)

[源码](../economic/macro_usa_em.go)

<a id="macrousabuildingpermits"></a>

## MacroUsaBuildingPermits

```go
func MacroUsaBuildingPermits() ([]MacroEconomicItem, error)
```

MacroUsaBuildingPermits 美国营建许可总数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_building\_permits](https://datacenter.jin10.com/reportType/dc_usa_building_permits)

[源码](../economic/macro_usa_em.go)

<a id="macrousabusinessinventories"></a>

## MacroUsaBusinessInventories

```go
func MacroUsaBusinessInventories() ([]MacroEconomicItem, error)
```

MacroUsaBusinessInventories 美国商业库存月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_business\_inventories](https://datacenter.jin10.com/reportType/dc_usa_business_inventories)

[源码](../economic/macro_usa_em.go)

<a id="macrousacbconsumerconfidence"></a>

## MacroUsaCbConsumerConfidence

```go
func MacroUsaCbConsumerConfidence() ([]MacroEconomicItem, error)
```

MacroUsaCbConsumerConfidence 美国谘商会消费者信心指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_cb\_consumer\_confidence](https://datacenter.jin10.com/reportType/dc_usa_cb_consumer_confidence)

[源码](../economic/macro_usa_em.go)

<a id="macrousacftccholding"></a>

## MacroUsaCftcCHolding

```go
func MacroUsaCftcCHolding() ([]CFTCItem, error)
```

MacroUsaCftcCHolding 美国商品期货交易委员会CFTC商品类非商业持仓报告 数据区间从 1983-01-07 至今 [https://datacenter.jin10.com/reportType/dc\_cftc\_c\_report](https://datacenter.jin10.com/reportType/dc_cftc_c_report)

[源码](../economic/macro_usa_em.go)

<a id="macrousacftcmerchantcurrencyholding"></a>

## MacroUsaCftcMerchantCurrencyHolding

```go
func MacroUsaCftcMerchantCurrencyHolding() ([]CFTCItem, error)
```

MacroUsaCftcMerchantCurrencyHolding 美国商品期货交易委员会CFTC外汇类商业持仓报告 数据区间从 1986-01-15 至今 [https://datacenter.jin10.com/reportType/dc\_cftc\_merchant\_currency](https://datacenter.jin10.com/reportType/dc_cftc_merchant_currency)

[源码](../economic/macro_usa_em.go)

<a id="macrousacftcmerchantgoodsholding"></a>

## MacroUsaCftcMerchantGoodsHolding

```go
func MacroUsaCftcMerchantGoodsHolding() ([]CFTCItem, error)
```

MacroUsaCftcMerchantGoodsHolding 美国商品期货交易委员会CFTC商品类商业持仓报告 数据区间从 1986-01-15 至今 [https://datacenter.jin10.com/reportType/dc\_cftc\_merchant\_goods](https://datacenter.jin10.com/reportType/dc_cftc_merchant_goods)

[源码](../economic/macro_usa_em.go)

<a id="macrousacftcncholding"></a>

## MacroUsaCftcNcHolding

```go
func MacroUsaCftcNcHolding() ([]CFTCItem, error)
```

MacroUsaCftcNcHolding 美国商品期货交易委员会CFTC外汇类非商业持仓报告 数据区间从 1983-01-07 至今 [https://datacenter.jin10.com/reportType/dc\_cftc\_nc\_report](https://datacenter.jin10.com/reportType/dc_cftc_nc_report)

[源码](../economic/macro_usa_em.go)

<a id="macrousacmemerchantgoodsholding"></a>

## MacroUsaCmeMerchantGoodsHolding

```go
func MacroUsaCmeMerchantGoodsHolding() ([]CMEItem, error)
```

MacroUsaCmeMerchantGoodsHolding CME贵金属报告 数据区间从 2018-04-05 至今 [https://datacenter.jin10.com/org](https://datacenter.jin10.com/org)

[源码](../economic/macro_usa_em.go)

<a id="macrousacorecpimonthly"></a>

## MacroUsaCoreCpiMonthly

```go
func MacroUsaCoreCpiMonthly() ([]MacroEconomicItem, error)
```

MacroUsaCoreCpiMonthly 美国核心CPI月率报告 数据区间从 1970-01-01 至今 [https://datacenter.jin10.com/reportType/dc\_usa\_core\_cpi](https://datacenter.jin10.com/reportType/dc_usa_core_cpi)

[源码](../economic/macro_usa_em.go)

<a id="macrousacorepceprice"></a>

## MacroUsaCorePcePrice

```go
func MacroUsaCorePcePrice() ([]MacroEconomicItem, error)
```

MacroUsaCorePcePrice 美国核心PCE物价指数年率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_core\_pce\_price](https://datacenter.jin10.com/reportType/dc_usa_core_pce_price)

[源码](../economic/macro_usa_em.go)

<a id="macrousacoreppi"></a>

## MacroUsaCorePpi

```go
func MacroUsaCorePpi() ([]MacroEconomicItem, error)
```

MacroUsaCorePpi 美国核心生产者物价指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_core\_ppi](https://datacenter.jin10.com/reportType/dc_usa_core_ppi)

[源码](../economic/macro_usa_em.go)

<a id="macrousacpimonthly"></a>

## MacroUsaCpiMonthly

```go
func MacroUsaCpiMonthly() ([]MacroEconomicItem, error)
```

MacroUsaCpiMonthly 美国CPI月率报告 数据区间从 1970-01-01 至今 [https://datacenter.jin10.com/reportType/dc\_usa\_cpi](https://datacenter.jin10.com/reportType/dc_usa_cpi)

[源码](../economic/macro_usa_em.go)

<a id="macrousacpiyoy"></a>

## MacroUsaCpiYoy

```go
func MacroUsaCpiYoy() ([]EastMoneyEconomicItem, error)
```

MacroUsaCpiYoy 美国CPI年率报告（东方财富） 数据区间从 2008 至今 [https://data.eastmoney.com/cjsj/foreign\_0\_12.html](https://data.eastmoney.com/cjsj/foreign_0_12.html)

[源码](../economic/macro_usa_em.go)

<a id="macrousacrudeinner"></a>

## MacroUsaCrudeInner

```go
func MacroUsaCrudeInner() ([]CrudeOilProductionItem, error)
```

MacroUsaCrudeInner 美国原油产量报告 数据区间从 1983-01-07 至今 [https://datacenter.jin10.com/reportType/dc\_eia\_crude\_oil\_produce](https://datacenter.jin10.com/reportType/dc_eia_crude_oil_produce)

[源码](../economic/macro_usa_em.go)

<a id="macrousacurrentaccount"></a>

## MacroUsaCurrentAccount

```go
func MacroUsaCurrentAccount() ([]MacroEconomicItem, error)
```

MacroUsaCurrentAccount 美国经常账报告 [https://datacenter.jin10.com/reportType/dc\_usa\_current\_account](https://datacenter.jin10.com/reportType/dc_usa_current_account)

[源码](../economic/macro_usa_em.go)

<a id="macrousadurablegoodsorders"></a>

## MacroUsaDurableGoodsOrders

```go
func MacroUsaDurableGoodsOrders() ([]MacroEconomicItem, error)
```

MacroUsaDurableGoodsOrders 美国耐用品订单月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_durable\_goods\_orders](https://datacenter.jin10.com/reportType/dc_usa_durable_goods_orders)

[源码](../economic/macro_usa_em.go)

<a id="macrousaeiacruderate"></a>

## MacroUsaEiaCrudeRate

```go
func MacroUsaEiaCrudeRate() ([]MacroEconomicItem, error)
```

MacroUsaEiaCrudeRate 美国EIA原油库存报告 [https://datacenter.jin10.com/reportType/dc\_usa\_eia\_crude\_rate](https://datacenter.jin10.com/reportType/dc_usa_eia_crude_rate)

[源码](../economic/macro_usa_em.go)

<a id="macrousaexisthomesales"></a>

## MacroUsaExistHomeSales

```go
func MacroUsaExistHomeSales() ([]MacroEconomicItem, error)
```

MacroUsaExistHomeSales 美国成屋销售总数年化报告 [https://datacenter.jin10.com/reportType/dc\_usa\_exist\_home\_sales](https://datacenter.jin10.com/reportType/dc_usa_exist_home_sales)

[源码](../economic/macro_usa_em.go)

<a id="macrousaexportprice"></a>

## MacroUsaExportPrice

```go
func MacroUsaExportPrice() ([]MacroEconomicItem, error)
```

MacroUsaExportPrice 美国出口价格指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_export\_price](https://datacenter.jin10.com/reportType/dc_usa_export_price)

[源码](../economic/macro_usa_em.go)

<a id="macrousafactoryorders"></a>

## MacroUsaFactoryOrders

```go
func MacroUsaFactoryOrders() ([]MacroEconomicItem, error)
```

MacroUsaFactoryOrders 美国工厂订单月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_factory\_orders](https://datacenter.jin10.com/reportType/dc_usa_factory_orders)

[源码](../economic/macro_usa_em.go)

<a id="macrousagdpmonthly"></a>

## MacroUsaGdpMonthly

```go
func MacroUsaGdpMonthly() ([]MacroEconomicItem, error)
```

MacroUsaGdpMonthly 美国国内生产总值(GDP)报告 数据区间从 2008-02-28 至今 [https://datacenter.jin10.com/reportType/dc\_usa\_gdp](https://datacenter.jin10.com/reportType/dc_usa_gdp)

[源码](../economic/macro_usa_em.go)

<a id="macrousahousepriceindex"></a>

## MacroUsaHousePriceIndex

```go
func MacroUsaHousePriceIndex() ([]MacroEconomicItem, error)
```

MacroUsaHousePriceIndex 美国FHFA房价指数月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_house\_price\_index](https://datacenter.jin10.com/reportType/dc_usa_house_price_index)

[源码](../economic/macro_usa_em.go)

<a id="macrousahousestarts"></a>

## MacroUsaHouseStarts

```go
func MacroUsaHouseStarts() ([]MacroEconomicItem, error)
```

MacroUsaHouseStarts 美国新屋开工总数年化报告 [https://datacenter.jin10.com/reportType/dc\_usa\_house\_starts](https://datacenter.jin10.com/reportType/dc_usa_house_starts)

[源码](../economic/macro_usa_em.go)

<a id="macrousaimportprice"></a>

## MacroUsaImportPrice

```go
func MacroUsaImportPrice() ([]MacroEconomicItem, error)
```

MacroUsaImportPrice 美国进口物价指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_import\_price](https://datacenter.jin10.com/reportType/dc_usa_import_price)

[源码](../economic/macro_usa_em.go)

<a id="macrousaindustrialproduction"></a>

## MacroUsaIndustrialProduction

```go
func MacroUsaIndustrialProduction() ([]MacroEconomicItem, error)
```

MacroUsaIndustrialProduction 美国工业产出月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_industrial\_production](https://datacenter.jin10.com/reportType/dc_usa_industrial_production)

[源码](../economic/macro_usa_em.go)

<a id="macrousainitialjobless"></a>

## MacroUsaInitialJobless

```go
func MacroUsaInitialJobless() ([]MacroEconomicItem, error)
```

MacroUsaInitialJobless 美国初请失业金人数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_initial\_jobless](https://datacenter.jin10.com/reportType/dc_usa_initial_jobless)

[源码](../economic/macro_usa_em.go)

<a id="macrousaismnonpmi"></a>

## MacroUsaIsmNonPmi

```go
func MacroUsaIsmNonPmi() ([]MacroEconomicItem, error)
```

MacroUsaIsmNonPmi 美国ISM非制造业PMI报告 [https://datacenter.jin10.com/reportType/dc\_usa\_ism\_non\_pmi](https://datacenter.jin10.com/reportType/dc_usa_ism_non_pmi)

[源码](../economic/macro_usa_em.go)

<a id="macrousaismpmi"></a>

## MacroUsaIsmPmi

```go
func MacroUsaIsmPmi() ([]MacroEconomicItem, error)
```

MacroUsaIsmPmi 美国ISM制造业PMI报告 [https://datacenter.jin10.com/reportType/dc\_usa\_ism\_pmi](https://datacenter.jin10.com/reportType/dc_usa_ism_pmi)

[源码](../economic/macro_usa_em.go)

<a id="macrousajobcuts"></a>

## MacroUsaJobCuts

```go
func MacroUsaJobCuts() ([]MacroEconomicItem, error)
```

MacroUsaJobCuts 美国挑战者企业裁员人数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_job\_cuts](https://datacenter.jin10.com/reportType/dc_usa_job_cuts)

[源码](../economic/macro_usa_em.go)

<a id="macrousalmci"></a>

## MacroUsaLmci

```go
func MacroUsaLmci() ([]MacroEconomicItem, error)
```

MacroUsaLmci 美联储劳动力市场状况指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_lmci](https://datacenter.jin10.com/reportType/dc_usa_lmci)

[源码](../economic/macro_usa_em.go)

<a id="macrousamichiganconsumersentiment"></a>

## MacroUsaMichiganConsumerSentiment

```go
func MacroUsaMichiganConsumerSentiment() ([]MacroEconomicItem, error)
```

MacroUsaMichiganConsumerSentiment 美国密歇根大学消费者信心指数初值报告 [https://datacenter.jin10.com/reportType/dc\_usa\_michigan\_consumer\_sentiment](https://datacenter.jin10.com/reportType/dc_usa_michigan_consumer_sentiment)

[源码](../economic/macro_usa_em.go)

<a id="macrousanahbhousemarketindex"></a>

## MacroUsaNahbHouseMarketIndex

```go
func MacroUsaNahbHouseMarketIndex() ([]MacroEconomicItem, error)
```

MacroUsaNahbHouseMarketIndex 美国NAHB房产市场指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_nahb\_house\_market\_index](https://datacenter.jin10.com/reportType/dc_usa_nahb_house_market_index)

[源码](../economic/macro_usa_em.go)

<a id="macrousanewhomesales"></a>

## MacroUsaNewHomeSales

```go
func MacroUsaNewHomeSales() ([]MacroEconomicItem, error)
```

MacroUsaNewHomeSales 美国新屋销售总数年化报告 [https://datacenter.jin10.com/reportType/dc\_usa\_new\_home\_sales](https://datacenter.jin10.com/reportType/dc_usa_new_home_sales)

[源码](../economic/macro_usa_em.go)

<a id="macrousanfibsmallbusiness"></a>

## MacroUsaNfibSmallBusiness

```go
func MacroUsaNfibSmallBusiness() ([]MacroEconomicItem, error)
```

MacroUsaNfibSmallBusiness 美国NFIB小型企业信心指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_nfib\_small\_business](https://datacenter.jin10.com/reportType/dc_usa_nfib_small_business)

[源码](../economic/macro_usa_em.go)

<a id="macrousanonfarm"></a>

## MacroUsaNonFarm

```go
func MacroUsaNonFarm() ([]MacroEconomicItem, error)
```

MacroUsaNonFarm 美国非农就业人数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_non\_farm](https://datacenter.jin10.com/reportType/dc_usa_non_farm)

[源码](../economic/macro_usa_em.go)

<a id="macrousapendinghomesales"></a>

## MacroUsaPendingHomeSales

```go
func MacroUsaPendingHomeSales() ([]MacroEconomicItem, error)
```

MacroUsaPendingHomeSales 美国成屋签约销售指数月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_pending\_home\_sales](https://datacenter.jin10.com/reportType/dc_usa_pending_home_sales)

[源码](../economic/macro_usa_em.go)

<a id="macrousapersonalspending"></a>

## MacroUsaPersonalSpending

```go
func MacroUsaPersonalSpending() ([]MacroEconomicItem, error)
```

MacroUsaPersonalSpending 美国个人支出月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_personal\_spending](https://datacenter.jin10.com/reportType/dc_usa_personal_spending)

[源码](../economic/macro_usa_em.go)

<a id="macrousaphs"></a>

## MacroUsaPhs

```go
func MacroUsaPhs() ([]EastMoneyEconomicItem, error)
```

MacroUsaPhs 美国未决房屋销售月率报告（东方财富） [https://data.eastmoney.com/cjsj/foreign\_0\_5.html](https://data.eastmoney.com/cjsj/foreign_0_5.html)

[源码](../economic/macro_usa_em.go)

<a id="macrousapmi"></a>

## MacroUsaPmi

```go
func MacroUsaPmi() ([]MacroEconomicItem, error)
```

MacroUsaPmi 美国Markit制造业PMI报告 [https://datacenter.jin10.com/reportType/dc\_usa\_pmi](https://datacenter.jin10.com/reportType/dc_usa_pmi)

[源码](../economic/macro_usa_em.go)

<a id="macrousappi"></a>

## MacroUsaPpi

```go
func MacroUsaPpi() ([]MacroEconomicItem, error)
```

MacroUsaPpi 美国生产者物价指数报告 [https://datacenter.jin10.com/reportType/dc\_usa\_ppi](https://datacenter.jin10.com/reportType/dc_usa_ppi)

[源码](../economic/macro_usa_em.go)

<a id="macrousarealconsumerspending"></a>

## MacroUsaRealConsumerSpending

```go
func MacroUsaRealConsumerSpending() ([]MacroEconomicItem, error)
```

MacroUsaRealConsumerSpending 美国实际个人消费支出季率初值报告 [https://datacenter.jin10.com/reportType/dc\_usa\_real\_consumer\_spending](https://datacenter.jin10.com/reportType/dc_usa_real_consumer_spending)

[源码](../economic/macro_usa_em.go)

<a id="macrousaretailsales"></a>

## MacroUsaRetailSales

```go
func MacroUsaRetailSales() ([]MacroEconomicItem, error)
```

MacroUsaRetailSales 美国零售销售月率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_retail\_sales](https://datacenter.jin10.com/reportType/dc_usa_retail_sales)

[源码](../economic/macro_usa_em.go)

<a id="macrousarigcount"></a>

## MacroUsaRigCount

```go
func MacroUsaRigCount() ([]RigCountItem, error)
```

MacroUsaRigCount 贝克休斯钻井平台报告 数据区间从 2008-03-17 至今 [https://datacenter.jin10.com/reportType/dc\_rig\_count\_summary](https://datacenter.jin10.com/reportType/dc_rig_count_summary)

[源码](../economic/macro_usa_em.go)

<a id="macrousaservicespmi"></a>

## MacroUsaServicesPmi

```go
func MacroUsaServicesPmi() ([]MacroEconomicItem, error)
```

MacroUsaServicesPmi 美国Markit服务业PMI初值报告 [https://datacenter.jin10.com/reportType/dc\_usa\_services\_pmi](https://datacenter.jin10.com/reportType/dc_usa_services_pmi)

[源码](../economic/macro_usa_em.go)

<a id="macrousaspcs20"></a>

## MacroUsaSpcs20

```go
func MacroUsaSpcs20() ([]MacroEconomicItem, error)
```

MacroUsaSpcs20 美国S&P/CS20座大城市房价指数年率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_spcs20](https://datacenter.jin10.com/reportType/dc_usa_spcs20)

[源码](../economic/macro_usa_em.go)

<a id="macrousatradebalance"></a>

## MacroUsaTradeBalance

```go
func MacroUsaTradeBalance() ([]MacroEconomicItem, error)
```

MacroUsaTradeBalance 美国贸易帐报告 [https://datacenter.jin10.com/reportType/dc\_usa\_trade\_balance](https://datacenter.jin10.com/reportType/dc_usa_trade_balance)

[源码](../economic/macro_usa_em.go)

<a id="macrousaunemploymentrate"></a>

## MacroUsaUnemploymentRate

```go
func MacroUsaUnemploymentRate() ([]MacroEconomicItem, error)
```

MacroUsaUnemploymentRate 美国失业率报告 [https://datacenter.jin10.com/reportType/dc\_usa\_unemployment\_rate](https://datacenter.jin10.com/reportType/dc_usa_unemployment_rate)

[源码](../economic/macro_usa_em.go)
