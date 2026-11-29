<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# event

[API 索引](README.md) · [Go 源码](../event) · [维护说明](maintenance.md)

## 目录

- [`GetCityCode`](#getcitycode)
- [`GetCityName`](#getcityname)
- [`GetProvinceCode`](#getprovincecode)
- [`GetProvinceName`](#getprovincename)
- [`MigrationAreaBaidu`](#migrationareabaidu)
- [`MigrationScaleBaidu`](#migrationscalebaidu)

<a id="getcitycode"></a>

## GetCityCode

```go
func GetCityCode(name string) string
```

GetCityCode 根据城市名称获取城市代码

[源码](../event/cons.go)

<a id="getcityname"></a>

## GetCityName

```go
func GetCityName(code string) string
```

GetCityName 根据城市代码获取城市名称

[源码](../event/cons.go)

<a id="getprovincecode"></a>

## GetProvinceCode

```go
func GetProvinceCode(name string) string
```

GetProvinceCode 根据省份名称获取省份代码

[源码](../event/cons.go)

<a id="getprovincename"></a>

## GetProvinceName

```go
func GetProvinceName(code string) string
```

GetProvinceName 根据省份代码获取省份名称

[源码](../event/cons.go)

<a id="migrationareabaidu"></a>

## MigrationAreaBaidu

```go
func MigrationAreaBaidu(area, indicator, date string) ([]MigrationAreaItem, error)
```

MigrationAreaBaidu 百度地图慧眼-百度迁徙-迁入/迁出地详情 area: 省份或城市全称 indicator: "move\_in" 迁入 或 "move\_out" 迁出 date: 查询日期，格式 "20230922"

[源码](../event/migration.go)

<a id="migrationscalebaidu"></a>

## MigrationScaleBaidu

```go
func MigrationScaleBaidu(area, indicator string) ([]MigrationScaleItem, error)
```

MigrationScaleBaidu 百度地图慧眼-百度迁徙-迁徙规模 area: 省份或城市全称 indicator: "move\_in" 迁入 或 "move\_out" 迁出

[源码](../event/migration.go)
