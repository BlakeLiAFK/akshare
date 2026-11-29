<!-- 由 tools/gendoc.go 生成，请修改 Go 源码后重新生成。 -->

# energy

[API 索引](README.md) · [Go 源码](../energy) · [维护说明](maintenance.md)

## 目录

- [`EnergyCarbonBJ`](#energycarbonbj)
- [`EnergyCarbonDomestic`](#energycarbondomestic)
- [`EnergyCarbonEU`](#energycarboneu)
- [`EnergyCarbonGZ`](#energycarbongz)
- [`EnergyCarbonHB`](#energycarbonhb)
- [`EnergyCarbonSZ`](#energycarbonsz)
- [`EnergyOilDetail`](#energyoildetail)
- [`EnergyOilHist`](#energyoilhist)

<a id="energycarbonbj"></a>

## EnergyCarbonBJ

```go
func EnergyCarbonBJ() ([]EnergyCarbonBJItem, error)
```

EnergyCarbonBJ 北京市碳排放权电子交易平台-北京市碳排放权公开交易行情 [https://www.bjets.com.cn/article/jyxx/](https://www.bjets.com.cn/article/jyxx/)

[源码](../energy/energy_carbon.go)

<a id="energycarbondomestic"></a>

## EnergyCarbonDomestic

```go
func EnergyCarbonDomestic(symbol string) ([]EnergyCarbonDomesticItem, error)
```

EnergyCarbonDomestic 碳交易网-行情信息 symbol: 地区，可选 {"湖北", "上海", "北京", "重庆", "广东", "天津", "深圳", "福建"}

[源码](../energy/energy_carbon.go)

<a id="energycarboneu"></a>

## EnergyCarbonEU

```go
func EnergyCarbonEU() ([]EnergyCarbonSZItem, error)
```

EnergyCarbonEU 深圳碳排放交易所-国际碳情 [http://www.cerx.cn/dailynewsOuter/index.htm](http://www.cerx.cn/dailynewsOuter/index.htm)

[源码](../energy/energy_carbon.go)

<a id="energycarbongz"></a>

## EnergyCarbonGZ

```go
func EnergyCarbonGZ() ([]EnergyCarbonGZItem, error)
```

EnergyCarbonGZ 广州碳排放权交易中心-行情信息 [http://www.cnemission.com/article/hqxx/](http://www.cnemission.com/article/hqxx/)

[源码](../energy/energy_carbon.go)

<a id="energycarbonhb"></a>

## EnergyCarbonHB

```go
func EnergyCarbonHB() ([]EnergyCarbonHBItem, error)
```

EnergyCarbonHB 湖北碳排放权交易中心-现货交易数据-配额-每日概况 [http://www.hbets.cn/](http://www.hbets.cn/)

[源码](../energy/energy_carbon.go)

<a id="energycarbonsz"></a>

## EnergyCarbonSZ

```go
func EnergyCarbonSZ() ([]EnergyCarbonSZItem, error)
```

EnergyCarbonSZ 深圳碳排放交易所-国内碳情 [http://www.cerx.cn/dailynewsCN/index.htm](http://www.cerx.cn/dailynewsCN/index.htm)

[源码](../energy/energy_carbon.go)

<a id="energyoildetail"></a>

## EnergyOilDetail

```go
func EnergyOilDetail(date string) ([]EnergyOilDetailItem, error)
```

EnergyOilDetail 全国各地区的汽油和柴油油价 date: 日期，格式 "20220517"

[源码](../energy/energy_oil_em.go)

<a id="energyoilhist"></a>

## EnergyOilHist

```go
func EnergyOilHist() ([]EnergyOilHistItem, error)
```

EnergyOilHist 汽柴油历史调价信息

[源码](../energy/energy_oil_em.go)
