<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# pro

[API 索引](README.md) · [Go 源码](../pro) · [维护说明](maintenance.md)

## 用法示例

```go
package main

import (
	"fmt"
	"log"

	"github.com/BlakeLiAFK/akshare/pro"
)

func main() {
	// 预先配置 AKSHARE_TOKEN；不要把凭据写进源码。
	client, err := pro.ProApi("")
	if err != nil {
		log.Fatal(err)
	}
	data, err := client.VarietyAll()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)
}
```

## 目录

- [`(*DataApi).BrokerPositions`](#dataapi-brokerpositions)
- [`(*DataApi).IndexInfo`](#dataapi-indexinfo)
- [`(*DataApi).IndexKline`](#dataapi-indexkline)
- [`(*DataApi).IndexMember`](#dataapi-indexmember)
- [`(*DataApi).IndexWeights`](#dataapi-indexweights)
- [`(*DataApi).LongPool`](#dataapi-longpool)
- [`(*DataApi).Query`](#dataapi-query)
- [`(*DataApi).QueryList`](#dataapi-querylist)
- [`(*DataApi).ShortPool`](#dataapi-shortpool)
- [`(*DataApi).VarietyAll`](#dataapi-varietyall)
- [`(*DataApi).VarietyPositions`](#dataapi-varietypositions)
- [`NewDataApi`](#newdataapi)
- [`ProApi`](#proapi)
- [`SetToken`](#settoken)

<a id="dataapi-brokerpositions"></a>

## (*DataApi).BrokerPositions

```go
func (d *DataApi) BrokerPositions(broker, date string) ([]map[string]interface{}, error)
```

BrokerPositions 获取席位持仓数据

[源码](../pro/client.go)

<a id="dataapi-indexinfo"></a>

## (*DataApi).IndexInfo

```go
func (d *DataApi) IndexInfo(indexID string) ([]map[string]interface{}, error)
```

IndexInfo 获取指数信息

[源码](../pro/client.go)

<a id="dataapi-indexkline"></a>

## (*DataApi).IndexKline

```go
func (d *DataApi) IndexKline(indexID string) ([]map[string]interface{}, error)
```

IndexKline 获取指数行情数据

[源码](../pro/client.go)

<a id="dataapi-indexmember"></a>

## (*DataApi).IndexMember

```go
func (d *DataApi) IndexMember(indexID string) ([]map[string]interface{}, error)
```

IndexMember 获取指数沉淀资金数据

[源码](../pro/client.go)

<a id="dataapi-indexweights"></a>

## (*DataApi).IndexWeights

```go
func (d *DataApi) IndexWeights(indexID, date string) ([]map[string]interface{}, error)
```

IndexWeights 获取指数权重数据

[源码](../pro/client.go)

<a id="dataapi-longpool"></a>

## (*DataApi).LongPool

```go
func (d *DataApi) LongPool(date string) ([]map[string]interface{}, error)
```

LongPool 获取龙虎牛熊多头合约池

[源码](../pro/client.go)

<a id="dataapi-query"></a>

## (*DataApi).Query

```go
func (d *DataApi) Query(apiName string, kwargs ...string) (map[string]interface{}, error)
```

Query 通用查询接口

参数:

  - apiName: 需要调取的接口名称
  - kwargs: 请求参数

返回:

  - map\[string]interface{}: 返回的JSON数据
  - error: 错误信息

[源码](../pro/client.go)

<a id="dataapi-querylist"></a>

## (*DataApi).QueryList

```go
func (d *DataApi) QueryList(apiName string, kwargs ...string) ([]map[string]interface{}, error)
```

QueryList 查询返回列表数据

参数:

  - apiName: 需要调取的接口名称
  - kwargs: 请求参数

返回:

  - \[]map\[string]interface{}: 返回的列表数据
  - error: 错误信息

[源码](../pro/client.go)

<a id="dataapi-shortpool"></a>

## (*DataApi).ShortPool

```go
func (d *DataApi) ShortPool(date string) ([]map[string]interface{}, error)
```

ShortPool 获取龙虎牛熊空头合约池

[源码](../pro/client.go)

<a id="dataapi-varietyall"></a>

## (*DataApi).VarietyAll

```go
func (d *DataApi) VarietyAll() ([]map[string]interface{}, error)
```

VarietyAll 获取商品列表数据

[源码](../pro/client.go)

<a id="dataapi-varietypositions"></a>

## (*DataApi).VarietyPositions

```go
func (d *DataApi) VarietyPositions(symbol, date string) ([]map[string]interface{}, error)
```

VarietyPositions 获取合约持仓数据

[源码](../pro/client.go)

<a id="newdataapi"></a>

## NewDataApi

```go
func NewDataApi(token string, timeout int) *DataApi
```

NewDataApi 创建新的数据API客户端

参数:

  - token: API接口TOKEN，用于用户认证
  - timeout: 超时设置（秒），默认10秒

返回:

  - \*DataApi: 数据API客户端

[源码](../pro/client.go)

<a id="proapi"></a>

## ProApi

```go
func ProApi(token string) (*DataApi, error)
```

ProApi 初始化 pro API

第一次可以通过设置环境变量 AKSHARE\_TOKEN 来记录自己的token凭证 临时token可以通过本参数传入

参数:

  - token: API token，为空则从环境变量或文件读取

返回:

  - \*DataApi: 数据API客户端
  - error: 错误信息

[源码](../pro/data_pro.go)

<a id="settoken"></a>

## SetToken

```go
func SetToken(token string) error
```

SetToken 设置token到环境变量

[源码](../pro/data_pro.go)
