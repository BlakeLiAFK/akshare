<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# movie

[API 索引](README.md) · [Go 源码](../movie) · [维护说明](maintenance.md)

## 目录

- [`BusinessValueArtist`](#businessvalueartist)
- [`MovieBoxofficeCinemaDaily`](#movieboxofficecinemadaily)
- [`MovieBoxofficeCinemaWeekly`](#movieboxofficecinemaweekly)
- [`MovieBoxofficeDaily`](#movieboxofficedaily)
- [`MovieBoxofficeMonthly`](#movieboxofficemonthly)
- [`MovieBoxofficeRealtime`](#movieboxofficerealtime)
- [`MovieBoxofficeWeekly`](#movieboxofficeweekly)
- [`MovieBoxofficeYearly`](#movieboxofficeyearly)
- [`MovieBoxofficeYearlyFirstWeek`](#movieboxofficeyearlyfirstweek)
- [`OnlineValueArtist`](#onlinevalueartist)
- [`VideoTv`](#videotv)
- [`VideoVarietyShow`](#videovarietyshow)

<a id="businessvalueartist"></a>

## BusinessValueArtist

```go
func BusinessValueArtist() ([]BusinessValueArtistItem, error)
```

BusinessValueArtist 获取艺恩-艺人-艺人商业价值

目标地址: [https://www.endata.com.cn/Marketing/Artist/business.html](https://www.endata.com.cn/Marketing/Artist/business.html)

返回:

  - \[]BusinessValueArtistItem: 艺人商业价值数据列表
  - error: 错误信息

注意: 此接口需要解密

[源码](../movie/artist_yien.go)

<a id="movieboxofficecinemadaily"></a>

## MovieBoxofficeCinemaDaily

```go
func MovieBoxofficeCinemaDaily(date string) ([]MovieBoxofficeCinemaDailyItem, error)
```

MovieBoxofficeCinemaDaily 获取电影票房-影院票房-日票房排行

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Cinema/day.html](https://www.endata.com.cn/BoxOffice/BO/Cinema/day.html)

参数:

  - date: 日期，格式 "20240219"

返回:

  - \[]MovieBoxofficeCinemaDailyItem: 影院日票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficecinemaweekly"></a>

## MovieBoxofficeCinemaWeekly

```go
func MovieBoxofficeCinemaWeekly(date string) ([]MovieBoxofficeCinemaWeeklyItem, error)
```

MovieBoxofficeCinemaWeekly 获取电影票房-影院票房-周票房排行

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Cinema/week.html](https://www.endata.com.cn/BoxOffice/BO/Cinema/week.html)

参数:

  - date: 日期，格式 "20240219"

返回:

  - \[]MovieBoxofficeCinemaWeeklyItem: 影院周票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficedaily"></a>

## MovieBoxofficeDaily

```go
func MovieBoxofficeDaily(date string) ([]MovieBoxofficeDailyItem, error)
```

MovieBoxofficeDaily 获取电影票房-单日票房

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Day/index.html](https://www.endata.com.cn/BoxOffice/BO/Day/index.html)

参数:

  - date: 日期，格式 "20240219"

返回:

  - \[]MovieBoxofficeDailyItem: 单日票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficemonthly"></a>

## MovieBoxofficeMonthly

```go
func MovieBoxofficeMonthly(date string) ([]MovieBoxofficeMonthlyItem, error)
```

MovieBoxofficeMonthly 获取电影票房-单月票房

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Month/oneMonth.html](https://www.endata.com.cn/BoxOffice/BO/Month/oneMonth.html)

参数:

  - date: 日期，格式 "20240218"

返回:

  - \[]MovieBoxofficeMonthlyItem: 单月票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficerealtime"></a>

## MovieBoxofficeRealtime

```go
func MovieBoxofficeRealtime() ([]MovieBoxofficeRealtimeItem, error)
```

MovieBoxofficeRealtime 获取电影票房-实时票房

目标地址: [https://ys.endata.cn/BoxOffice/Movie](https://ys.endata.cn/BoxOffice/Movie)

返回:

  - \[]MovieBoxofficeRealtimeItem: 实时票房数据列表
  - error: 错误信息

注意: 仅解析可直接读取的响应；不能解密时返回错误，不提供示例数据。

[源码](../movie/movie_yien.go)

<a id="movieboxofficeweekly"></a>

## MovieBoxofficeWeekly

```go
func MovieBoxofficeWeekly(date string) ([]MovieBoxofficeWeeklyItem, error)
```

MovieBoxofficeWeekly 获取电影票房-单周票房

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Week/oneWeek.html](https://www.endata.com.cn/BoxOffice/BO/Week/oneWeek.html)

参数:

  - date: 日期，格式 "20240218"

返回:

  - \[]MovieBoxofficeWeeklyItem: 单周票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficeyearly"></a>

## MovieBoxofficeYearly

```go
func MovieBoxofficeYearly(date string) ([]MovieBoxofficeYearlyItem, error)
```

MovieBoxofficeYearly 获取电影票房-年度票房

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Year/index.html](https://www.endata.com.cn/BoxOffice/BO/Year/index.html)

参数:

  - date: 日期，格式 "20240218"

返回:

  - \[]MovieBoxofficeYearlyItem: 年度票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="movieboxofficeyearlyfirstweek"></a>

## MovieBoxofficeYearlyFirstWeek

```go
func MovieBoxofficeYearlyFirstWeek(date string) ([]MovieBoxofficeYearlyFirstWeekItem, error)
```

MovieBoxofficeYearlyFirstWeek 获取电影票房-年度票房-年度首周票房

目标地址: [https://www.endata.com.cn/BoxOffice/BO/Year/firstWeek.html](https://www.endata.com.cn/BoxOffice/BO/Year/firstWeek.html)

参数:

  - date: 日期，格式 "20201018"，获取该日期所在年度的年度首周票房数据

返回:

  - \[]MovieBoxofficeYearlyFirstWeekItem: 年度首周票房数据列表
  - error: 错误信息

[源码](../movie/movie_yien.go)

<a id="onlinevalueartist"></a>

## OnlineValueArtist

```go
func OnlineValueArtist() ([]OnlineValueArtistItem, error)
```

OnlineValueArtist 获取艺恩-艺人-艺人流量价值

目标地址: [https://www.endata.com.cn/Marketing/Artist/business.html](https://www.endata.com.cn/Marketing/Artist/business.html)

返回:

  - \[]OnlineValueArtistItem: 艺人流量价值数据列表
  - error: 错误信息

注意: 此接口需要解密

[源码](../movie/artist_yien.go)

<a id="videotv"></a>

## VideoTv

```go
func VideoTv() ([]VideoTvItem, error)
```

VideoTv 获取艺恩-视频放映-电视剧集

目标地址: [https://www.endata.com.cn/Video/index.html](https://www.endata.com.cn/Video/index.html)

返回:

  - \[]VideoTvItem: 电视剧集数据列表
  - error: 错误信息

注意: 此接口需要解密

[源码](../movie/video_yien.go)

<a id="videovarietyshow"></a>

## VideoVarietyShow

```go
func VideoVarietyShow() ([]VideoVarietyShowItem, error)
```

VideoVarietyShow 获取艺恩-视频放映-综艺节目

目标地址: [https://www.endata.com.cn/Video/index.html](https://www.endata.com.cn/Video/index.html)

返回:

  - \[]VideoVarietyShowItem: 综艺节目数据列表
  - error: 错误信息

注意: 此接口需要解密

[源码](../movie/video_yien.go)
