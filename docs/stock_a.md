<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# stock_a

[API 索引](README.md) · [Go 源码](../stock_a) · [维护说明](maintenance.md)

## 目录

- [`StockBoardConceptNameEm`](#stockboardconceptnameem)
- [`StockIndividualFundFlowRank`](#stockindividualfundflowrank)
- [`StockZhASpotEm`](#stockzhaspotem)

<a id="stockboardconceptnameem"></a>

## StockBoardConceptNameEm

```go
func StockBoardConceptNameEm() (dataframe.DataFrame, error)
```

StockBoardConceptNameEm 东方财富网-行情中心-沪深京板块-概念板块-名称 [https://quote.eastmoney.com/center/boardlist.html#concept\_board](https://quote.eastmoney.com/center/boardlist.html#concept_board)

[源码](../stock_a/stock_board_concept_name_em.go)

<a id="stockindividualfundflowrank"></a>

## StockIndividualFundFlowRank

```go
func StockIndividualFundFlowRank(indicator string) (dataframe.DataFrame, error)
```

StockIndividualFundFlowRank 东方财富网-数据中心-资金流向-排名 [https://data.eastmoney.com/zjlx/detail.html](https://data.eastmoney.com/zjlx/detail.html) indicator: "今日", "3日", "5日", "10日"

[源码](../stock_a/stock_individual_fund_flow_rank.go)

<a id="stockzhaspotem"></a>

## StockZhASpotEm

```go
func StockZhASpotEm() (dataframe.DataFrame, error)
```

StockZhASpotEm 东方财富网-沪深京 A 股-实时行情 [https://quote.eastmoney.com/center/gridlist.html#hs\_a\_board](https://quote.eastmoney.com/center/gridlist.html#hs_a_board)

[源码](../stock_a/stock_zh_a_spot.go)
