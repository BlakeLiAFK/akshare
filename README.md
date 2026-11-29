# AKShare-Go

[![离线回归](https://github.com/BlakeLiAFK/akshare/actions/workflows/offline.yml/badge.svg?branch=master)](https://github.com/BlakeLiAFK/akshare/actions/workflows/offline.yml)
[![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8)](https://go.dev/)
[![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

用 Go 获取 A 股、ETF、指数、期货和宏观经济数据。可直接嵌入 Go 程序，无需运行 Python，适合写数据采集脚本、整理历史数据和搭建研究工具。

本项目是 [Python AKShare](https://github.com/akfamily/akshare) 的独立 Go 移植。两者的接口名、返回类型和覆盖范围并不完全一致。

[接口索引](docs/README.md) · [维护与兼容性](docs/maintenance.md) · [报告问题](https://github.com/BlakeLiAFK/akshare/issues)

## 快速开始

需要 **Go 1.24.0 或更高版本**。在已有 Go 模块中执行；没有模块时，先运行 `go mod init example.com/akshare-demo`。

```sh
go get github.com/BlakeLiAFK/akshare/stock@master
```

将下面的代码保存为 `main.go`，然后运行 `go run .`。示例查询平安银行（`000001`）在指定日期内的东财日线，输出日期和未复权收盘价。

```go
package main

import (
	"fmt"
	"log"

	"github.com/BlakeLiAFK/akshare/stock"
)

func main() {
	bars, err := stock.StockZhAHist("000001", "daily", "20261123", "20261127", "")
	if err != nil {
		log.Fatal(err)
	}
	for _, bar := range bars {
		fmt.Printf("%s  %.2f\n", bar.Date.Format("2006-01-02"), bar.Close)
	}
}
```

目前还没有版本标签。命令从 `master` 安装，Go 会将解析出的伪版本写入 `go.mod`；在项目里提交 `go.mod` 和 `go.sum`，便于复现。

## 从哪个包开始？

| 我想查 | 包与入口 |
| --- | --- |
| A 股历史行情 | [`stock`](docs/stock.md) · `StockZhAHist`（东方财富）；[`stock_feature`](docs/stock_feature.md) · `StockZhAHistTx`（腾讯） |
| ETF 历史行情 | [`fund`](docs/fund.md) · `FundEtfHistEm` |
| 指数行情 | [`index`](docs/index.md) · `IndexZHAHist` |
| 交易日历 | [`tool`](docs/tool.md) · `ToolTradeDateHistSina` |
| 期货、债券和宏观经济 | [`futures`](docs/futures.md)、[`bond`](docs/bond.md)、[`economic`](docs/economic.md) |

## 使用注意

- **区分错误和无数据。** 限流、请求失败和响应格式变化不代表没有交易记录。比较不同数据源时，也要核对复权口径和成交量单位。
- **独立配置。** 全局代理和超时的变更只影响新请求。自行发送的 HTTP 请求可用 `utils.NewHTTPClient` 隔离配置；现有数据函数和 `WithProxy` 仍使用进程默认客户端。
- **检查旧接口。** 已停发的数据和缺少真实适配器的入口会返回错误。参见[维护说明](docs/maintenance.md)中的具体列表。

## 开发与贡献

新增或修复解析器时，建议附上脱敏响应样本，覆盖正常数据、空结果和上游错误。报告问题时，请注明库版本、函数名、入参和实际错误，不要附带凭据。

```sh
go test ./... -run '^TestMaintenance' -count=1
go test ./utils -count=1
```

上述测试不请求真实行情。部分旧集成测试依赖外部站点，建议按包按需运行。

## 致谢

感谢 [AKFamily / AKShare](https://github.com/akfamily/akshare) 提供原始实现与文档。数据由东方财富、腾讯证券、新浪财经、同花顺及相关交易所等第三方来源提供。

## 许可证

代码采用 [MIT](LICENSE)，并保留 AKFamily 的版权声明。第三方数据及附带资源不因代码采用 MIT 而自动获得再分发许可。数据仅供参考，不构成投资建议。
