<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# futures

[API 索引](README.md) · [Go 源码](../futures) · [维护说明](maintenance.md)

## 目录

- [`ChineseToEnglish`](#chinesetoenglish)
- [`FindChinese`](#findchinese)
- [`FuturesCFFEXRankTable`](#futurescffexranktable)
- [`FuturesCZCERankTable`](#futuresczceranktable)
- [`FuturesComexInventoryFunc`](#futurescomexinventoryfunc)
- [`FuturesContractDetailEMFunc`](#futurescontractdetailemfunc)
- [`FuturesContractDetailFunc`](#futurescontractdetailfunc)
- [`FuturesDCEPositionRank`](#futuresdcepositionrank)
- [`FuturesDeliveryCZCE`](#futuresdeliveryczce)
- [`FuturesDeliveryDCE`](#futuresdeliverydce)
- [`FuturesDeliverySHFE`](#futuresdeliveryshfe)
- [`FuturesForeignCommodityRealtimeFunc`](#futuresforeigncommodityrealtimefunc)
- [`FuturesForeignCommoditySubscribeExchangeSymbol`](#futuresforeigncommoditysubscribeexchangesymbol)
- [`FuturesForeignHistEM`](#futuresforeignhistem)
- [`FuturesGFEXPositionRank`](#futuresgfexpositionrank)
- [`FuturesGFEXWarehouseReceipt`](#futuresgfexwarehousereceipt)
- [`FuturesHFMinuteEMFunc`](#futureshfminuteemfunc)
- [`FuturesHFSpotEMFunc`](#futureshfspotemfunc)
- [`FuturesHQSubscribeExchangeSymbol`](#futureshqsubscribeexchangesymbol)
- [`FuturesHistEMFunc`](#futureshistemfunc)
- [`FuturesHistTableEMFunc`](#futureshisttableemfunc)
- [`FuturesIndexCCIDX`](#futuresindexccidx)
- [`FuturesInventoryEMFunc`](#futuresinventoryemfunc)
- [`FuturesNewsSHMET`](#futuresnewsshmet)
- [`FuturesRankSum`](#futuresranksum)
- [`FuturesRuleEMFunc`](#futuresruleemfunc)
- [`FuturesRuleFunc`](#futuresrulefunc)
- [`FuturesSHFERankTable`](#futuresshferanktable)
- [`FuturesSHFEWarehouseReceipt`](#futuresshfewarehousereceipt)
- [`FuturesSpotPrice`](#futuresspotprice)
- [`FuturesSpotPriceDaily`](#futuresspotpricedaily)
- [`FuturesSpotPricePrevious`](#futuresspotpriceprevious)
- [`FuturesSymbolMarkFunc`](#futuressymbolmarkfunc)
- [`FuturesToSpotCZCE`](#futurestospotczce)
- [`FuturesToSpotDCE`](#futurestospotdce)
- [`FuturesToSpotSHFE`](#futurestospotshfe)
- [`FuturesWarehouseReceiptCZCE`](#futureswarehousereceiptczce)
- [`FuturesWarehouseReceiptDCE`](#futureswarehousereceiptdce)
- [`FuturesZhDailySina`](#futureszhdailysina)
- [`FuturesZhMinuteSina`](#futureszhminutesina)
- [`FuturesZhRealtimeFunc`](#futureszhrealtimefunc)
- [`FuturesZhSpotFunc`](#futureszhspotfunc)
- [`GetCFFEXDaily`](#getcffexdaily)
- [`GetCZCEDaily`](#getczcedaily)
- [`GetDCEDaily`](#getdcedaily)
- [`GetFuturesDaily`](#getfuturesdaily)
- [`GetGFEXDaily`](#getgfexdaily)
- [`GetINEDaily`](#getinedaily)
- [`GetRollYield`](#getrollyield)
- [`GetRollYieldBar`](#getrollyieldbar)
- [`GetSHFEDaily`](#getshfedaily)
- [`SymbolMarket`](#symbolmarket)
- [`SymbolVarieties`](#symbolvarieties)

<a id="chinesetoenglish"></a>

## ChineseToEnglish

```go
func ChineseToEnglish(chineseVar string) string
```

ChineseToEnglish 将期货品种中文名称映射为英文缩写

[源码](../futures/symbol_var.go)

<a id="findchinese"></a>

## FindChinese

```go
func FindChinese(s string) string
```

FindChinese 提取字符串中的中文字符

[源码](../futures/symbol_var.go)

<a id="futurescffexranktable"></a>

## FuturesCFFEXRankTable

```go
func FuturesCFFEXRankTable(date string, varsList []string) (map[string][]PositionRank, error)
```

FuturesCFFEXRankTable 中国金融期货交易所前20会员持仓排名数据

数据源: [http://www.cffex.com.cn/ccpm/](http://www.cffex.com.cn/ccpm/)

参数:

  - date: 交易日，格式 "20240509"
  - varsList: 合约品种列表，如 \[]string{"IF", "IC"}，为空则返回所有

返回:

  - map\[string]\[]PositionRank: 按合约分组的持仓排名数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futuresczceranktable"></a>

## FuturesCZCERankTable

```go
func FuturesCZCERankTable(date string) (map[string][]PositionRank, error)
```

FuturesCZCERankTable 郑州商品交易所前20会员持仓排名数据

数据源: [https://www.czce.com.cn/cn/jysj/ccpm/H077003004index\_1.htm](https://www.czce.com.cn/cn/jysj/ccpm/H077003004index_1.htm)

参数:

  - date: 交易日，格式 "20240509"

返回:

  - map\[string]\[]PositionRank: 按合约分组的持仓排名数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futurescomexinventoryfunc"></a>

## FuturesComexInventoryFunc

```go
func FuturesComexInventoryFunc(symbol string) ([]FuturesComexInventory, error)
```

FuturesComexInventoryFunc 东方财富-COMEX库存数据

数据源: [https://data.eastmoney.com/pmetal/comex/by.html](https://data.eastmoney.com/pmetal/comex/by.html)

参数:

  - symbol: 品种，可选 "黄金", "白银"

返回:

  - \[]FuturesComexInventory: COMEX库存数据
  - error: 错误信息

[源码](../futures/futures_comex_em.go)

<a id="futurescontractdetailemfunc"></a>

## FuturesContractDetailEMFunc

```go
func FuturesContractDetailEMFunc(symbol string) ([]FuturesContractDetail, error)
```

FuturesContractDetailEMFunc 查询期货合约详情-东方财富

数据源: [https://quote.eastmoney.com/qihuo/v2602F.html](https://quote.eastmoney.com/qihuo/v2602F.html)

参数:

  - symbol: 合约代码，如 "v2602F"

返回:

  - \[]FuturesContractDetail: 期货合约详情
  - error: 错误信息

[源码](../futures/futures_contract_detail.go)

<a id="futurescontractdetailfunc"></a>

## FuturesContractDetailFunc

```go
func FuturesContractDetailFunc(symbol string) ([]FuturesContractDetail, error)
```

FuturesContractDetailFunc 查询期货合约详情-新浪

数据源: [https://finance.sina.com.cn/futures/quotes/V2101.shtml](https://finance.sina.com.cn/futures/quotes/V2101.shtml)

参数:

  - symbol: 合约代码，如 "AP2101"

返回:

  - \[]FuturesContractDetail: 期货合约详情
  - error: 错误信息

[源码](../futures/futures_contract_detail.go)

<a id="futuresdcepositionrank"></a>

## FuturesDCEPositionRank

```go
func FuturesDCEPositionRank(date string, varsList []string) (map[string][]PositionRank, error)
```

FuturesDCEPositionRank 大连商品交易所-每日持仓排名-具体合约

数据源: [http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/rtj/rcjccpm/index.html](http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/rtj/rcjccpm/index.html)

参数:

  - date: 交易日，格式 "20240509"
  - varsList: 品种列表，如 \[]string{"M", "Y"}，为空则返回所有

返回:

  - map\[string]\[]PositionRank: 按合约分组的持仓排名数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futuresdeliveryczce"></a>

## FuturesDeliveryCZCE

```go
func FuturesDeliveryCZCE(date string) ([]DeliveryCZCE, error)
```

FuturesDeliveryCZCE 郑州商品交易所-月度交割查询

数据源: [http://www.czce.com.cn/cn/jysj/ydjgcx/H770316index\_1.htm](http://www.czce.com.cn/cn/jysj/ydjgcx/H770316index_1.htm)

参数:

  - date: 年月日，格式 "20210112"

返回:

  - \[]DeliveryCZCE: 月度交割数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futuresdeliverydce"></a>

## FuturesDeliveryDCE

```go
func FuturesDeliveryDCE(date string) ([]DeliveryDCE, error)
```

FuturesDeliveryDCE 大连商品交易所-交割统计

数据源: [http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/jgtj/jgsj/index.html](http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/jgtj/jgsj/index.html)

参数:

  - date: 年月，格式 "202312"

返回:

  - \[]DeliveryDCE: 交割统计数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futuresdeliveryshfe"></a>

## FuturesDeliverySHFE

```go
func FuturesDeliverySHFE(date string) ([]DeliverySHFE, error)
```

FuturesDeliverySHFE 上海期货交易所-交割情况表

数据源: [https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx](https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx)

参数:

  - date: 年月，格式 "202312"

返回:

  - \[]DeliverySHFE: 交割情况数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futuresforeigncommodityrealtimefunc"></a>

## FuturesForeignCommodityRealtimeFunc

```go
func FuturesForeignCommodityRealtimeFunc(symbol string) ([]FuturesForeignCommodityRealtime, error)
```

FuturesForeignCommodityRealtime 获取外盘期货实时行情

数据源: [https://finance.sina.com.cn/money/future/hf.html](https://finance.sina.com.cn/money/future/hf.html)

参数:

  - symbol: 品种代码，可以是单个代码或用逗号分隔的多个代码，如 "CT,NID" 或 \["XAU"]

返回:

  - \[]FuturesForeignCommodityRealtime: 外盘期货实时行情
  - error: 错误信息

[源码](../futures/futures_hq_sina.go)

<a id="futuresforeigncommoditysubscribeexchangesymbol"></a>

## FuturesForeignCommoditySubscribeExchangeSymbol

```go
func FuturesForeignCommoditySubscribeExchangeSymbol() ([]string, error)
```

FuturesForeignCommoditySubscribeExchangeSymbol 获取需要订阅的外盘期货代码列表

数据源: [https://finance.sina.com.cn/money/future/hf.html](https://finance.sina.com.cn/money/future/hf.html)

返回:

  - \[]string: 代码列表
  - error: 错误信息

[源码](../futures/futures_hq_sina.go)

<a id="futuresforeignhistem"></a>

## FuturesForeignHistEM

```go
func FuturesForeignHistEM(symbol, period, startDate, endDate string) ([]FuturesForeign, error)
```

FuturesForeignHistEM 东方财富-外盘期货历史数据

数据源: [https://quote.eastmoney.com/qihuo/CL.html](https://quote.eastmoney.com/qihuo/CL.html)

参数:

  - symbol: 期货代码，如 "CL" (原油), "GC" (黄金), "SI" (白银)
  - period: 周期，可选 "daily", "weekly", "monthly"
  - startDate: 开始日期，格式 "19900101"
  - endDate: 结束日期，格式 "20500101"

返回:

  - \[]FuturesForeign: 外盘期货历史数据
  - error: 错误信息

[源码](../futures/futures_foreign.go)

<a id="futuresgfexpositionrank"></a>

## FuturesGFEXPositionRank

```go
func FuturesGFEXPositionRank(date string, varsList []string) (map[string][]PositionRank, error)
```

FuturesGFEXPositionRank 广州期货交易所-日成交持仓排名

数据源: [http://www.gfex.com.cn/gfex/rcjccpm/hqsj\_tjsj.shtml](http://www.gfex.com.cn/gfex/rcjccpm/hqsj_tjsj.shtml)

参数:

  - date: 交易日，格式 "20240509"
  - varsList: 品种列表，如 \[]string{"SI", "LC"}，为空则返回所有

返回:

  - map\[string]\[]PositionRank: 按合约分组的持仓排名数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futuresgfexwarehousereceipt"></a>

## FuturesGFEXWarehouseReceipt

```go
func FuturesGFEXWarehouseReceipt(date string) (map[string][]WarehouseReceiptGFEX, error)
```

FuturesGFEXWarehouseReceipt 广州期货交易所-行情数据-仓单日报

数据源: [http://www.gfex.com.cn/gfex/cdrb/hqsj\_tjsj.shtml](http://www.gfex.com.cn/gfex/cdrb/hqsj_tjsj.shtml)

参数:

  - date: 交易日，格式 "20240122"

返回:

  - map\[string]\[]WarehouseReceiptGFEX: 按品种分组的仓单日报数据
  - error: 错误信息

[源码](../futures/futures_warehouse_receipt.go)

<a id="futureshfminuteemfunc"></a>

## FuturesHFMinuteEMFunc

```go
func FuturesHFMinuteEMFunc(symbol string) ([]FuturesHFMinuteEM, error)
```

FuturesHFMinuteEMFunc 东方财富-高频期货分钟数据

数据源: [https://quote.eastmoney.com/qihuo/sc2501.html](https://quote.eastmoney.com/qihuo/sc2501.html)

参数:

  - symbol: 合约代码，如 "sc2501"

返回:

  - \[]FuturesHFMinuteEM: 高频期货分钟数据
  - error: 错误信息

[源码](../futures/futures_hf_em.go)

<a id="futureshfspotemfunc"></a>

## FuturesHFSpotEMFunc

```go
func FuturesHFSpotEMFunc(symbol string) ([]FuturesHFSpotEM, error)
```

FuturesHFSpotEMFunc 东方财富-高频期货实时行情

数据源: [https://quote.eastmoney.com/center/gridlist.html#futures\_qhjy](https://quote.eastmoney.com/center/gridlist.html#futures_qhjy)

参数:

  - symbol: 市场类型，可选: "全部合约", "上期所", "大商所", "郑商所", "中金所", "上期能源", "广期所"

返回:

  - \[]FuturesHFSpotEM: 高频期货实时行情
  - error: 错误信息

[源码](../futures/futures_hf_em.go)

<a id="futureshqsubscribeexchangesymbol"></a>

## FuturesHQSubscribeExchangeSymbol

```go
func FuturesHQSubscribeExchangeSymbol() ([]FuturesHQSubscribeSymbol, error)
```

FuturesHQSubscribeExchangeSymbol 获取外盘期货品种对照表

数据源: [https://finance.sina.com.cn/money/future/hf.html](https://finance.sina.com.cn/money/future/hf.html)

返回:

  - \[]FuturesHQSubscribeSymbol: 品种对照表
  - error: 错误信息

[源码](../futures/futures_hq_sina.go)

<a id="futureshistemfunc"></a>

## FuturesHistEMFunc

```go
func FuturesHistEMFunc(symbol, period, startDate, endDate string) ([]FuturesHistEM, error)
```

FuturesHistEM 东方财富-期货行情-历史数据

数据源: [https://qhweb.eastmoney.com/quote](https://qhweb.eastmoney.com/quote)

参数:

  - symbol: 期货代码，如 "热卷主连", "RB2505"
  - period: 周期，可选 "daily", "weekly", "monthly"
  - startDate: 开始日期，格式 "19900101"
  - endDate: 结束日期，格式 "20500101"

返回:

  - \[]FuturesHistEM: 历史行情数据
  - error: 错误信息

[源码](../futures/futures_hist_em.go)

<a id="futureshisttableemfunc"></a>

## FuturesHistTableEMFunc

```go
func FuturesHistTableEMFunc() ([]FuturesHistTableEM, error)
```

FuturesHistTableEM 东方财富-期货行情-交易所品种对照表

数据源: [https://quote.eastmoney.com/qihuo/al2505.html](https://quote.eastmoney.com/qihuo/al2505.html)

返回:

  - \[]FuturesHistTableEM: 品种对照表
  - error: 错误信息

[源码](../futures/futures_hist_em.go)

<a id="futuresindexccidx"></a>

## FuturesIndexCCIDX

```go
func FuturesIndexCCIDX(symbol string) ([]CCIIndex, error)
```

FuturesIndexCCIDX 中证商品指数-商品指数-日频率

数据源: [http://www.ccidx.com/index.html](http://www.ccidx.com/index.html)

参数:

  - symbol: 指数名称，可选 "中证商品期货指数", "中证商品期货价格指数"

返回:

  - \[]CCIIndex: 商品指数数据
  - error: 错误信息

[源码](../futures/futures_index_ccidx.go)

<a id="futuresinventoryemfunc"></a>

## FuturesInventoryEMFunc

```go
func FuturesInventoryEMFunc(symbol string) ([]FuturesInventoryEM, error)
```

FuturesInventoryEMFunc 东方财富-期货库存数据

数据源: [https://data.eastmoney.com/ifdata/kcsj.html](https://data.eastmoney.com/ifdata/kcsj.html)

参数:

  - symbol: 品种代码或中文名称，如 "a", "豆一"

返回:

  - \[]FuturesInventoryEM: 期货库存数据
  - error: 错误信息

[源码](../futures/futures_inventory_em.go)

<a id="futuresnewsshmet"></a>

## FuturesNewsSHMET

```go
func FuturesNewsSHMET(symbol string) ([]SHMETNews, error)
```

FuturesNewsSHMET 上海金属网-快讯

数据源: [https://www.shmet.com/newsFlash/newsFlash.html](https://www.shmet.com/newsFlash/newsFlash.html)

参数:

  - symbol: 类别，可选 "全部", "要闻", "VIP", "财经", "铜", "铝", "铅", "锌", "镍", "锡", "贵金属", "小金属"

返回:

  - \[]SHMETNews: 快讯数据
  - error: 错误信息

[源码](../futures/futures_news_shmet.go)

<a id="futuresranksum"></a>

## FuturesRankSum

```go
func FuturesRankSum(date string, varsList []string) ([]PositionRankSum, error)
```

FuturesRankSum 获取指定交易日五个期货交易所前5/10/15/20会员持仓排名汇总数据

参数:

  - date: 交易日，格式 "20240509"
  - varsList: 合约品种列表，为空则返回所有

返回:

  - \[]PositionRankSum: 持仓排名汇总数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futuresruleemfunc"></a>

## FuturesRuleEMFunc

```go
func FuturesRuleEMFunc() ([]FuturesRuleEM, error)
```

FuturesRuleEMFunc 东方财富网-期货行情-品种及交易规则

数据源: [https://portal.eastmoneyfutures.com/pages/service/jyts.html#jyrl](https://portal.eastmoneyfutures.com/pages/service/jyts.html#jyrl)

返回:

  - \[]FuturesRuleEM: 品种及交易规则
  - error: 错误信息

[源码](../futures/futures_rule_em.go)

<a id="futuresrulefunc"></a>

## FuturesRuleFunc

```go
func FuturesRuleFunc(date string) ([]FuturesRule, error)
```

FuturesRuleFunc 国泰君安期货-交易日历数据表

数据源: [https://www.gtjaqh.com/pc/calendar.html](https://www.gtjaqh.com/pc/calendar.html)

参数:

  - date: 需要指定为交易日，且是近期的日期，格式 "20231205"

返回:

  - \[]FuturesRule: 交易日历数据
  - error: 错误信息

[源码](../futures/futures_rule.go)

<a id="futuresshferanktable"></a>

## FuturesSHFERankTable

```go
func FuturesSHFERankTable(date string, varsList []string) (map[string][]PositionRank, error)
```

FuturesSHFERankTable 上海期货交易所会员成交及持仓排名表

数据源: [https://www.shfe.com.cn/](https://www.shfe.com.cn/)

参数:

  - date: 交易日，格式 "20240509"
  - varsList: 合约品种列表，如 \[]string{"RB", "AL"}，为空则返回所有

返回:

  - map\[string]\[]PositionRank: 按合约分组的持仓排名数据
  - error: 错误信息

[源码](../futures/cot.go)

<a id="futuresshfewarehousereceipt"></a>

## FuturesSHFEWarehouseReceipt

```go
func FuturesSHFEWarehouseReceipt(date string) (map[string][]WarehouseReceiptSHFE, error)
```

FuturesSHFEWarehouseReceipt 上海期货交易所指定交割仓库期货仓单日报

数据源: [https://tsite.shfe.com.cn/statements/dataview.html?paramid=dailystock](https://tsite.shfe.com.cn/statements/dataview.html?paramid=dailystock)

参数:

  - date: 交易日，格式 "20200702"

返回:

  - map\[string]\[]WarehouseReceiptSHFE: 按品种分组的仓单日报数据
  - error: 错误信息

[源码](../futures/futures_warehouse_receipt.go)

<a id="futuresspotprice"></a>

## FuturesSpotPrice

```go
func FuturesSpotPrice(date string, varsList []string) ([]FuturesSpotBasis, error)
```

FuturesSpotPrice 获取指定交易日大宗商品现货价格及相应基差

数据源: [https://www.100ppi.com/sf/](https://www.100ppi.com/sf/)

参数:

  - date: 交易日，格式 "20240430"
  - varsList: 合约品种列表，如 \[]string{"RB", "AL"}，为空则返回所有

返回:

  - \[]FuturesSpotBasis: 现货基差数据
  - error: 错误信息

[源码](../futures/futures_basis.go)

<a id="futuresspotpricedaily"></a>

## FuturesSpotPriceDaily

```go
func FuturesSpotPriceDaily(startDay, endDay string, varsList []string) ([]FuturesSpotBasis, error)
```

FuturesSpotPriceDaily 获取指定时间段内大宗商品现货价格及相应基差

数据源: [https://www.100ppi.com/sf/](https://www.100ppi.com/sf/)

参数:

  - startDay: 开始日期，格式 "20210201"
  - endDay: 结束日期，格式 "20210208"
  - varsList: 合约品种列表，如 \[]string{"RB", "AL"}，为空则返回所有

返回:

  - \[]FuturesSpotBasis: 现货基差数据
  - error: 错误信息

[源码](../futures/futures_basis.go)

<a id="futuresspotpriceprevious"></a>

## FuturesSpotPricePrevious

```go
func FuturesSpotPricePrevious(date string) ([]FuturesSpotBasisPrevious, error)
```

FuturesSpotPricePrevious 获取具体交易日大宗商品现货价格及相应基差(历史格式)

数据源: [https://www.100ppi.com/sf2/](https://www.100ppi.com/sf2/)

参数:

  - date: 交易日，格式 "20240430"

返回:

  - \[]FuturesSpotBasisPrevious: 现货基差数据
  - error: 错误信息

[源码](../futures/futures_basis.go)

<a id="futuressymbolmarkfunc"></a>

## FuturesSymbolMarkFunc

```go
func FuturesSymbolMarkFunc() ([]FuturesSymbolMark, error)
```

FuturesSymbolMarkFunc 获取期货品种代码映射

数据源: [https://vip.stock.finance.sina.com.cn/quotes\_service/view/js/qihuohangqing.js](https://vip.stock.finance.sina.com.cn/quotes_service/view/js/qihuohangqing.js)

返回:

  - \[]FuturesSymbolMark: 期货品种代码映射
  - error: 错误信息

[源码](../futures/futures_zh_sina.go)

<a id="futurestospotczce"></a>

## FuturesToSpotCZCE

```go
func FuturesToSpotCZCE(date string) ([]ToSpotCZCE, error)
```

FuturesToSpotCZCE 郑州商品交易所-期转现统计

数据源: [http://www.czce.com.cn/cn/jysj/qzxtj/H770311index\_1.htm](http://www.czce.com.cn/cn/jysj/qzxtj/H770311index_1.htm)

参数:

  - date: 年月日，格式 "20231228"

返回:

  - \[]ToSpotCZCE: 期转现统计数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futurestospotdce"></a>

## FuturesToSpotDCE

```go
func FuturesToSpotDCE(date string) ([]ToSpotDCE, error)
```

FuturesToSpotDCE 大连商品交易所-期转现

数据源: [http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/jgtj/qzxcx/index.html](http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/jgtj/qzxcx/index.html)

参数:

  - date: 年月，格式 "202312"

返回:

  - \[]ToSpotDCE: 期转现数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futurestospotshfe"></a>

## FuturesToSpotSHFE

```go
func FuturesToSpotSHFE(date string) ([]ToSpotSHFE, error)
```

FuturesToSpotSHFE 上海期货交易所-期转现

数据源: [https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx](https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx)

参数:

  - date: 年月，格式 "202312"

返回:

  - \[]ToSpotSHFE: 期转现数据
  - error: 错误信息

[源码](../futures/futures_to_spot.go)

<a id="futureswarehousereceiptczce"></a>

## FuturesWarehouseReceiptCZCE

```go
func FuturesWarehouseReceiptCZCE(date string) (map[string][]WarehouseReceiptCZCE, error)
```

FuturesWarehouseReceiptCZCE 郑州商品交易所-交易数据-仓单日报

数据源: [http://www.czce.com.cn/cn/jysj/cdrb/H770310index\_1.htm](http://www.czce.com.cn/cn/jysj/cdrb/H770310index_1.htm)

参数:

  - date: 交易日，格式 "20200702"

返回:

  - map\[string]\[]WarehouseReceiptCZCE: 按品种分组的仓单日报数据
  - error: 错误信息

[源码](../futures/futures_warehouse_receipt.go)

<a id="futureswarehousereceiptdce"></a>

## FuturesWarehouseReceiptDCE

```go
func FuturesWarehouseReceiptDCE(date string) ([]WarehouseReceiptDCE, error)
```

FuturesWarehouseReceiptDCE 大连商品交易所-行情数据-统计数据-日统计-仓单日报

数据源: [http://www.dce.com.cn/dce/channel/list/187.html](http://www.dce.com.cn/dce/channel/list/187.html)

参数:

  - date: 交易日，格式 "20200702"

返回:

  - \[]WarehouseReceiptDCE: 仓单日报数据
  - error: 错误信息

[源码](../futures/futures_warehouse_receipt.go)

<a id="futureszhdailysina"></a>

## FuturesZhDailySina

```go
func FuturesZhDailySina(symbol string) ([]FuturesZhDaily, error)
```

FuturesZhDailySina 获取期货日线数据

数据源: [https://finance.sina.com.cn/futures/quotes/V2105.shtml](https://finance.sina.com.cn/futures/quotes/V2105.shtml)

参数:

  - symbol: 合约代码，如 "RB0", "RB2410"

返回:

  - \[]FuturesZhDaily: 期货日线数据
  - error: 错误信息

[源码](../futures/futures_zh_sina.go)

<a id="futureszhminutesina"></a>

## FuturesZhMinuteSina

```go
func FuturesZhMinuteSina(symbol, period string) ([]FuturesZhMinute, error)
```

FuturesZhMinuteSina 获取期货分钟数据

数据源: [https://vip.stock.finance.sina.com.cn/quotes\_service/view/qihuohangqing.html](https://vip.stock.finance.sina.com.cn/quotes_service/view/qihuohangqing.html)

参数:

  - symbol: 合约代码，如 "IF2008", "RB0"
  - period: 周期，可选 "1", "5", "15", "30", "60"

返回:

  - \[]FuturesZhMinute: 期货分钟数据
  - error: 错误信息

[源码](../futures/futures_zh_sina.go)

<a id="futureszhrealtimefunc"></a>

## FuturesZhRealtimeFunc

```go
func FuturesZhRealtimeFunc(symbol string) ([]FuturesZhRealtime, error)
```

FuturesZhRealtimeFunc 获取期货品种当前时刻所有可交易的合约实时数据

数据源: [https://vip.stock.finance.sina.com.cn/quotes\_service/view/qihuohangqing.html](https://vip.stock.finance.sina.com.cn/quotes_service/view/qihuohangqing.html)

参数:

  - symbol: 品种名称，如 "PTA", "螺纹钢" 等

返回:

  - \[]FuturesZhRealtime: 期货实时行情
  - error: 错误信息

[源码](../futures/futures_zh_sina.go)

<a id="futureszhspotfunc"></a>

## FuturesZhSpotFunc

```go
func FuturesZhSpotFunc(symbol, market string) ([]FuturesZhSpot, error)
```

FuturesZhSpotFunc 获取期货实时行情

数据源: [https://vip.stock.finance.sina.com.cn/quotes\_service/view/qihuohangqing.html](https://vip.stock.finance.sina.com.cn/quotes_service/view/qihuohangqing.html)

参数:

  - symbol: 合约代码，多个用逗号分隔，如 "V2309,V2401"
  - market: 市场类型，"CF" 为商品期货

返回:

  - \[]FuturesZhSpot: 期货实时行情
  - error: 错误信息

[源码](../futures/futures_zh_sina.go)

<a id="getcffexdaily"></a>

## GetCFFEXDaily

```go
func GetCFFEXDaily(date string) ([]FuturesDailyBar, error)
```

GetCFFEXDaily 中国金融期货交易所-日频率交易数据

数据源: [http://www.cffex.com.cn/rtj/](http://www.cffex.com.cn/rtj/)

参数:

  - date: 交易日，格式 "20100416"，数据开始时间为 20100416

返回:

  - \[]FuturesDailyBar: 日频率交易数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getczcedaily"></a>

## GetCZCEDaily

```go
func GetCZCEDaily(date string) ([]FuturesDailyBar, error)
```

GetCZCEDaily 郑州商品交易所-日频率-量价数据

数据源: [http://www.czce.com.cn/cn/jysj/mrhq/H770301index\_1.htm](http://www.czce.com.cn/cn/jysj/mrhq/H770301index_1.htm)

参数:

  - date: 日期，格式 "20050525"，日期需要大于 20100824

返回:

  - \[]FuturesDailyBar: 郑州商品交易所日频率量价数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getdcedaily"></a>

## GetDCEDaily

```go
func GetDCEDaily(date string) ([]FuturesDailyBar, error)
```

GetDCEDaily 大连商品交易所日交易数据

数据源: [http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/rtj/rxq/index.html](http://www.dce.com.cn/dalianshangpin/xqsj/tjsj26/rtj/rxq/index.html)

参数:

  - date: 交易日，格式 "20251027"

返回:

  - \[]FuturesDailyBar: 大连商品交易所日交易数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getfuturesdaily"></a>

## GetFuturesDaily

```go
func GetFuturesDaily(startDate, endDate, market string) ([]FuturesDailyBar, error)
```

GetFuturesDaily 交易所日交易数据

参数:

  - startDate: 开始日期，格式 "20220208"
  - endDate: 结束日期，格式 "20220208"
  - market: 交易所，可选 "CFFEX" 中金所, "CZCE" 郑商所, "SHFE" 上期所, "DCE" 大商所, "INE" 上期能源, "GFEX" 广期所

返回:

  - \[]FuturesDailyBar: 交易所日交易数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getgfexdaily"></a>

## GetGFEXDaily

```go
func GetGFEXDaily(date string) ([]FuturesDailyBar, error)
```

GetGFEXDaily 广州期货交易所-日频率-量价数据

数据源: [http://www.gfex.com.cn/gfex/rihq/hqsj\_tjsj.shtml](http://www.gfex.com.cn/gfex/rihq/hqsj_tjsj.shtml)

参数:

  - date: 日期，格式 "20221223"

返回:

  - \[]FuturesDailyBar: 广州期货交易所日频率量价数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getinedaily"></a>

## GetINEDaily

```go
func GetINEDaily(date string) ([]FuturesDailyBar, error)
```

GetINEDaily 上海国际能源交易中心-日频率-量价数据

数据源: [https://www.ine.cn/statements/daily/?paramid=kx](https://www.ine.cn/statements/daily/?paramid=kx)

参数:

  - date: 日期，格式 "20241129"

返回:

  - \[]FuturesDailyBar: 上海国际能源交易中心日频率量价数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="getrollyield"></a>

## GetRollYield

```go
func GetRollYield(date, variety, symbol1, symbol2 string, data []FuturesDailyBar) (*FuturesRollYield, error)
```

GetRollYield 指定交易日指定品种（主力和次主力）或任意两个合约的展期收益率

参数:

  - date: 日期，格式 "YYYYMMDD"
  - variety: 合约品种，如 "RB", "AL"
  - symbol1: 合约1（可选），如 "rb1810"
  - symbol2: 合约2（可选），如 "rb1812"
  - data: 日线数据（可选）

返回:

  - \*FuturesRollYield: 展期收益率数据
  - error: 错误信息

[源码](../futures/futures_roll_yield.go)

<a id="getrollyieldbar"></a>

## GetRollYieldBar

```go
func GetRollYieldBar(typeMethod, variety, date, startDay, endDay string) ([]FuturesRollYield, error)
```

GetRollYieldBar 展期收益率

参数:

  - typeMethod: 类型，可选: "symbol": 获取指定交易日指定品种所有交割月合约的收盘价 "var": 获取指定交易日所有品种两个主力合约的展期收益率(展期收益率横截面) "date": 获取指定品种每天的两个主力合约的展期收益率(展期收益率时间序列)
  - variety: 合约品种，如 "RB"
  - date: 指定交易日，格式 "YYYYMMDD"
  - startDay: 开始日期，格式 "YYYYMMDD"
  - endDay: 结束日期，格式 "YYYYMMDD"

返回:

  - \[]FuturesRollYield: 展期收益率数据
  - error: 错误信息

[源码](../futures/futures_roll_yield.go)

<a id="getshfedaily"></a>

## GetSHFEDaily

```go
func GetSHFEDaily(date string) ([]FuturesDailyBar, error)
```

GetSHFEDaily 上海期货交易所-日频率-量价数据

数据源: [https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx](https://tsite.shfe.com.cn/statements/dataview.html?paramid=kx)

参数:

  - date: 日期，格式 "20220415"

返回:

  - \[]FuturesDailyBar: 上海期货交易所日频率量价数据
  - error: 错误信息

[源码](../futures/futures_daily_bar.go)

<a id="symbolmarket"></a>

## SymbolMarket

```go
func SymbolMarket(symbolDetail string) string
```

SymbolMarket 根据品种代码获取交易所代码

[源码](../futures/symbol_var.go)

<a id="symbolvarieties"></a>

## SymbolVarieties

```go
func SymbolVarieties(contractCode string) string
```

SymbolVarieties 从合约代码中提取品种代码 例如: "ru1801" -> "RU"

[源码](../futures/symbol_var.go)
