<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# qdii

[API 索引](README.md) · [Go 源码](../qdii) · [维护说明](maintenance.md)

## 目录

- [`QdiiAIndexJsl`](#qdiiaindexjsl)
- [`QdiiECommJsl`](#qdiiecommjsl)
- [`QdiiEIndexJsl`](#qdiieindexjsl)

<a id="qdiiaindexjsl"></a>

## QdiiAIndexJsl

```go
func QdiiAIndexJsl() ([]QdiiItem, error)
```

QdiiAIndexJsl 获取集思录-T+0 QDII-亚洲市场-亚洲指数数据

目标地址: [https://www.jisilu.cn/data/qdii/#qdiia](https://www.jisilu.cn/data/qdii/#qdiia)

返回:

  - \[]QdiiItem: QDII基金数据列表
  - error: 错误信息

[源码](../qdii/qdii_jsl.go)

<a id="qdiiecommjsl"></a>

## QdiiECommJsl

```go
func QdiiECommJsl() ([]QdiiItem, error)
```

QdiiECommJsl 获取集思录-T+0 QDII-欧美市场-欧美商品数据

目标地址: [https://www.jisilu.cn/data/qdii/#qdiia](https://www.jisilu.cn/data/qdii/#qdiia)

返回:

  - \[]QdiiItem: QDII基金数据列表
  - error: 错误信息

[源码](../qdii/qdii_jsl.go)

<a id="qdiieindexjsl"></a>

## QdiiEIndexJsl

```go
func QdiiEIndexJsl() ([]QdiiItem, error)
```

QdiiEIndexJsl 获取集思录-T+0 QDII-欧美市场-欧美指数数据

目标地址: [https://www.jisilu.cn/data/qdii/#qdiia](https://www.jisilu.cn/data/qdii/#qdiia)

返回:

  - \[]QdiiItem: QDII基金数据列表
  - error: 错误信息

[源码](../qdii/qdii_jsl.go)
