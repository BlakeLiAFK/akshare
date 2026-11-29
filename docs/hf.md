<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# hf

[API 索引](README.md) · [Go 源码](../hf) · [维护说明](maintenance.md)

## 目录

- [`HfSp500`](#hfsp500)

<a id="hfsp500"></a>

## HfSp500

```go
func HfSp500(year string) ([]HfSp500Item, error)
```

HfSp500 获取S&P500高频分钟数据

数据源: [https://github.com/FutureSharks/financial-data](https://github.com/FutureSharks/financial-data)

参数:

  - year: 年份，从2012到2018

返回:

  - \[]HfSp500Item: S&P500分钟数据列表
  - error: 错误信息

[源码](../hf/hf_sp500.go)
