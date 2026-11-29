<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# qhkc

[API 索引](README.md) · [Go 源码](../qhkc) · [维护说明](maintenance.md)

## 目录

- [`GetProClient`](#getproclient)
- [`IndexInfo`](#indexinfo)
- [`IndexKline`](#indexkline)
- [`IndexMember`](#indexmember)
- [`IndexWeights`](#indexweights)

<a id="getproclient"></a>

## GetProClient

```go
func GetProClient(token string) (*pro.DataApi, error)
```

GetProClient 获取奇货可查API客户端

参数:

  - token: API token

返回:

  - \*pro.DataApi: 数据API客户端
  - error: 错误信息

[源码](../qhkc/qhkc_index.go)

<a id="indexinfo"></a>

## IndexInfo

```go
func IndexInfo(client *pro.DataApi, indexID string) ([]map[string]interface{}, error)
```

IndexInfo 获取指数信息

通过奇货可查API获取指数信息

参数:

  - client: 奇货可查API客户端
  - indexID: 指数ID

返回:

  - \[]map\[string]interface{}: 指数信息数据
  - error: 错误信息

[源码](../qhkc/qhkc_index.go)

<a id="indexkline"></a>

## IndexKline

```go
func IndexKline(client *pro.DataApi, indexID string) ([]map[string]interface{}, error)
```

IndexKline 获取指数行情数据

通过奇货可查API获取指数行情数据

参数:

  - client: 奇货可查API客户端
  - indexID: 指数ID

返回:

  - \[]map\[string]interface{}: 指数行情数据
  - error: 错误信息

[源码](../qhkc/qhkc_index.go)

<a id="indexmember"></a>

## IndexMember

```go
func IndexMember(client *pro.DataApi, indexID string) ([]map[string]interface{}, error)
```

IndexMember 获取指数沉淀资金数据

通过奇货可查API获取指数沉淀资金数据

参数:

  - client: 奇货可查API客户端
  - indexID: 指数ID

返回:

  - \[]map\[string]interface{}: 指数沉淀资金数据
  - error: 错误信息

[源码](../qhkc/qhkc_index.go)

<a id="indexweights"></a>

## IndexWeights

```go
func IndexWeights(client *pro.DataApi, indexID, date string) ([]map[string]interface{}, error)
```

IndexWeights 获取指数权重数据

通过奇货可查API获取指数权重数据

参数:

  - client: 奇货可查API客户端
  - indexID: 指数ID
  - date: 日期，格式 "2018-08-08"

返回:

  - \[]map\[string]interface{}: 指数权重数据
  - error: 错误信息

[源码](../qhkc/qhkc_index.go)
