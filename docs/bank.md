<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# bank

[API 索引](README.md) · [Go 源码](../bank) · [维护说明](maintenance.md)

## 目录

- [`BankFjcfPageUrl`](#bankfjcfpageurl)
- [`BankFjcfTableDetail`](#bankfjcftabledetail)
- [`BankFjcfTotalNum`](#bankfjcftotalnum)
- [`BankFjcfTotalPage`](#bankfjcftotalpage)

<a id="bankfjcfpageurl"></a>

## BankFjcfPageUrl

```go
func BankFjcfPageUrl(item string) (dataframe.DataFrame, error)
```

BankFjcfPageUrl 获取银保监分局行政处罚的分页数据列表

参数:

  - item: 项目类型，可选值："机关"、"本级"、"分局本级"

返回:

  - dataframe.DataFrame: 包含docId、subtitle、publishDate的数据列表
  - error: 错误信息

数据源: [http://www.cbirc.gov.cn](http://www.cbirc.gov.cn)

[源码](../bank/bank.go)

<a id="bankfjcftabledetail"></a>

## BankFjcfTableDetail

```go
func BankFjcfTableDetail(url string) (dataframe.DataFrame, error)
```

BankFjcfTableDetail 获取银保监分局行政处罚的详细表格数据

参数:

  - url: 文档URL，格式如 "[http://www.cbirc.gov.cn/cn/view/pages/ItemDetail.html?docId=xxxxx](http://www.cbirc.gov.cn/cn/view/pages/ItemDetail.html?docId=xxxxx)"

返回:

  - dataframe.DataFrame: 包含详细处罚信息的DataFrame
  - error: 错误信息

数据源: [http://www.cbirc.gov.cn](http://www.cbirc.gov.cn)

[源码](../bank/bank.go)

<a id="bankfjcftotalnum"></a>

## BankFjcfTotalNum

```go
func BankFjcfTotalNum(item string) (int, error)
```

BankFjcfTotalNum 获取银保监分局行政处罚的总记录数

参数:

  - item: 项目类型，可选值："机关"、"本级"、"分局本级"

返回:

  - int: 总记录数
  - error: 错误信息

数据源: [http://www.cbirc.gov.cn](http://www.cbirc.gov.cn)

[源码](../bank/bank.go)

<a id="bankfjcftotalpage"></a>

## BankFjcfTotalPage

```go
func BankFjcfTotalPage(item string) (int, error)
```

BankFjcfTotalPage 计算银保监分局行政处罚的总页数

参数:

  - item: 项目类型，可选值："机关"、"本级"、"分局本级"

返回:

  - int: 总页数
  - error: 错误信息

数据源: [http://www.cbirc.gov.cn](http://www.cbirc.gov.cn)

[源码](../bank/bank.go)
