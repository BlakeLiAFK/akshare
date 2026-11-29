<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# crypto

[API 索引](README.md) · [Go 源码](../crypto) · [维护说明](maintenance.md)

## 目录

- [`CryptoBitcoinCME`](#cryptobitcoincme)
- [`CryptoBitcoinHoldReport`](#cryptobitcoinholdreport)

<a id="cryptobitcoincme"></a>

## CryptoBitcoinCME

```go
func CryptoBitcoinCME(date string) (dataframe.DataFrame, error)
```

CryptoBitcoinCME 芝加哥商业交易所-比特币成交量报告

参数:

返回:

  - dataframe.DataFrame: 比特币成交量报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/reportType/dc\_cme\_btc\_report](https://datacenter.jin10.com/reportType/dc_cme_btc_report)

[源码](../crypto/crypto_bitcoin.go)

<a id="cryptobitcoinholdreport"></a>

## CryptoBitcoinHoldReport

```go
func CryptoBitcoinHoldReport() (dataframe.DataFrame, error)
```

CryptoBitcoinHoldReport 金十数据-比特币持仓报告

参数:

返回:

  - dataframe.DataFrame: 比特币持仓报告数据
  - error: 错误信息

数据源: [https://datacenter.jin10.com/dc\_report?name=bitcoint](https://datacenter.jin10.com/dc_report?name=bitcoint)

[源码](../crypto/crypto_bitcoin.go)
