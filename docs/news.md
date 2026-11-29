<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# news

[API 索引](README.md) · [Go 源码](../news) · [维护说明](maintenance.md)

## 目录

- [`NewsCctv`](#newscctv)
- [`NewsEconomicBaidu`](#newseconomicbaidu)
- [`NewsReportTimeBaidu`](#newsreporttimebaidu)
- [`NewsTradeNotifyDividendBaidu`](#newstradenotifydividendbaidu)
- [`NewsTradeNotifySuspendBaidu`](#newstradenotifysuspendbaidu)
- [`StockNewsEm`](#stocknewsem)

<a id="newscctv"></a>

## NewsCctv

```go
func NewsCctv(date string) ([]CctvNews, error)
```

NewsCctv 新闻联播文字稿 [https://tv.cctv.com/lm/xwlb](https://tv.cctv.com/lm/xwlb) date: 需要获取数据的日期，格式 YYYYMMDD，目前支持 20160203 年后

[源码](../news/news_cctv.go)

<a id="newseconomicbaidu"></a>

## NewsEconomicBaidu

```go
func NewsEconomicBaidu(date string, cookie string) ([]EconomicData, error)
```

NewsEconomicBaidu 百度股市通-经济数据 [https://gushitong.baidu.com/calendar](https://gushitong.baidu.com/calendar) date: 查询日期，格式 YYYYMMDD cookie: 可选的 cookie 字符串

[源码](../news/news_baidu.go)

<a id="newsreporttimebaidu"></a>

## NewsReportTimeBaidu

```go
func NewsReportTimeBaidu(date string, cookie string) ([]ReportTime, error)
```

NewsReportTimeBaidu 百度股市通-财报发行 [https://gushitong.baidu.com/calendar](https://gushitong.baidu.com/calendar) date: 查询日期，格式 YYYYMMDD cookie: 可选的 cookie 字符串

[源码](../news/news_baidu.go)

<a id="newstradenotifydividendbaidu"></a>

## NewsTradeNotifyDividendBaidu

```go
func NewsTradeNotifyDividendBaidu(date string, cookie string) ([]DividendNotify, error)
```

NewsTradeNotifyDividendBaidu 百度股市通-交易提醒-分红派息 [https://gushitong.baidu.com/calendar](https://gushitong.baidu.com/calendar) date: 查询日期，格式 YYYYMMDD cookie: 可选的 cookie 字符串

[源码](../news/news_baidu.go)

<a id="newstradenotifysuspendbaidu"></a>

## NewsTradeNotifySuspendBaidu

```go
func NewsTradeNotifySuspendBaidu(date string, cookie string) ([]SuspendNotify, error)
```

NewsTradeNotifySuspendBaidu 百度股市通-交易提醒-停复牌 [https://gushitong.baidu.com/calendar](https://gushitong.baidu.com/calendar) date: 查询日期，格式 YYYYMMDD cookie: 可选的 cookie 字符串

[源码](../news/news_baidu.go)

<a id="stocknewsem"></a>

## StockNewsEm

```go
func StockNewsEm(symbol string) ([]StockNews, error)
```

StockNewsEm 东方财富-个股新闻-最近 100 条新闻 [https://so.eastmoney.com/news/s?keyword=603777](https://so.eastmoney.com/news/s?keyword=603777) symbol: 股票代码

[源码](../news/news_stock.go)
