<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# qhkc_web

[API 索引](README.md) · [Go 源码](../qhkc_web) · [维护说明](maintenance.md)

## 目录

- [`QhkcWebBasis`](#qhkcwebbasis)
- [`QhkcWebInventory`](#qhkcwebinventory)
- [`QhkcWebProfit`](#qhkcwebprofit)

<a id="qhkcwebbasis"></a>

## QhkcWebBasis

```go
func QhkcWebBasis(symbol string) ([]BasisData, error)
```

QhkcWebBasis 获取奇货可查网页版基差数据

目标地址: [https://qhkch.com/](https://qhkch.com/)

参数:

  - symbol: 品种代码，如 "RB"

返回:

  - \[]BasisData: 基差数据列表
  - error: 错误信息

[源码](../qhkc_web/qhkc_web.go)

<a id="qhkcwebinventory"></a>

## QhkcWebInventory

```go
func QhkcWebInventory(symbol string) ([]InventoryData, error)
```

QhkcWebInventory 获取奇货可查网页版库存数据

目标地址: [https://qhkch.com/](https://qhkch.com/)

参数:

  - symbol: 品种代码，如 "RB"

返回:

  - \[]InventoryData: 库存数据列表
  - error: 错误信息

[源码](../qhkc_web/qhkc_web.go)

<a id="qhkcwebprofit"></a>

## QhkcWebProfit

```go
func QhkcWebProfit(symbol string) ([]map[string]interface{}, error)
```

QhkcWebProfit 获取奇货可查网页版利润数据

目标地址: [https://qhkch.com/](https://qhkch.com/)

参数:

  - symbol: 品种代码，如 "RB"

返回:

  - \[]map\[string]interface{}: 利润数据列表
  - error: 错误信息

[源码](../qhkc_web/qhkc_web.go)
