<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# air

[API 索引](README.md) · [Go 源码](../air) · [维护说明](maintenance.md)

## 目录

- [`AirCityTable`](#aircitytable)
- [`AirQualityHebei`](#airqualityhebei)
- [`AirQualityHist`](#airqualityhist)
- [`AirQualityRank`](#airqualityrank)
- [`AirQualityWatchPoint`](#airqualitywatchpoint)
- [`SunriseCityList`](#sunrisecitylist)
- [`SunriseDaily`](#sunrisedaily)
- [`SunriseMonthly`](#sunrisemonthly)

<a id="aircitytable"></a>

## AirCityTable

```go
func AirCityTable() (dataframe.DataFrame, error)
```

AirCityTable 获取真气网所有城市列表及其空气质量

数据源: 真气网 URL: [https://www.zq12369.com/environment.php](https://www.zq12369.com/environment.php)

返回:

  - dataframe.DataFrame: 包含序号、省份、城市、AQI、空气质量、PM2.5浓度、首要污染物
  - error: 错误信息

[源码](../air/air_zhenqi.go)

<a id="airqualityhebei"></a>

## AirQualityHebei

```go
func AirQualityHebei() (dataframe.DataFrame, error)
```

AirQualityHebei 获取河北省空气质量数据

数据源: 河北省环境监测 URL: [http://218.11.10.130:8080/api/hour/130000.xml](http://218.11.10.130:8080/api/hour/130000.xml)

返回:

  - dataframe.DataFrame: 包含城市、区域、监测点、AQI及各污染物数据
  - error: 错误信息

[源码](../air/air_hebei.go)

<a id="airqualityhist"></a>

## AirQualityHist

```go
func AirQualityHist(city, period, startDate, endDate string) (dataframe.DataFrame, error)
```

AirQualityHist 获取指定城市的历史空气质量数据

注意: 此接口需要JS加密，暂未完全实现

参数:

  - city: 城市名称（如"杭州"）
  - period: 数据周期，"hour"(小时)/"day"(天)/"month"(月)
  - startDate: 开始日期，格式 "20190327"
  - endDate: 结束日期，格式 "20200427"

返回:

  - dataframe.DataFrame: 历史空气质量数据
  - error: 错误信息

[源码](../air/air_zhenqi.go)

<a id="airqualityrank"></a>

## AirQualityRank

```go
func AirQualityRank() (dataframe.DataFrame, error)
```

AirQualityRank 获取空气质量排名

数据源: 真气网

返回:

  - dataframe.DataFrame: 城市空气质量排名
  - error: 错误信息

[源码](../air/air_zhenqi.go)

<a id="airqualitywatchpoint"></a>

## AirQualityWatchPoint

```go
func AirQualityWatchPoint(city, startDate, endDate string) (dataframe.DataFrame, error)
```

AirQualityWatchPoint 获取指定城市监测点的空气质量数据

注意: 此接口需要JS加密，暂未完全实现

参数:

  - city: 城市名称（如"杭州"），可通过 AirCityTable() 获取
  - startDate: 开始日期，格式 "20220408"
  - endDate: 结束日期，格式 "20220409"

返回:

  - dataframe.DataFrame: 监测点空气质量数据
  - error: 错误信息

[源码](../air/air_zhenqi.go)

<a id="sunrisecitylist"></a>

## SunriseCityList

```go
func SunriseCityList() ([]string, error)
```

SunriseCityList 获取支持查询日出日落数据的城市列表

数据源: Time and Date URL: [https://www.timeanddate.com/astronomy/china](https://www.timeanddate.com/astronomy/china)

返回:

  - \[]string: 城市名称列表（小写英文）
  - error: 错误信息

[源码](../air/sunrise.go)

<a id="sunrisedaily"></a>

## SunriseDaily

```go
func SunriseDaily(date, city string) (dataframe.DataFrame, error)
```

SunriseDaily 获取指定城市指定日期的日出日落数据

数据源: Time and Date URL: [https://www.timeanddate.com/sun/china/{city}](https://www.timeanddate.com/sun/china/{city})

参数:

  - date: 日期，格式 "20240428"
  - city: 城市名称（小写英文），如 "beijing"

返回:

  - dataframe.DataFrame: 包含日期、日出、日落、日照时长等数据
  - error: 错误信息

[源码](../air/sunrise.go)

<a id="sunrisemonthly"></a>

## SunriseMonthly

```go
func SunriseMonthly(date, city string) (dataframe.DataFrame, error)
```

SunriseMonthly 获取指定月份的每日日出日落数据

数据源: Time and Date

参数:

  - date: 日期（用于指定月份），格式 "20240428"
  - city: 城市名称（小写英文），如 "beijing"

返回:

  - dataframe.DataFrame: 包含整月的日出日落数据
  - error: 错误信息

[源码](../air/sunrise.go)
