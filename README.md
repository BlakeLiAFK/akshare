# AKShare - Go

[![Go Version](https://img.shields.io/badge/Go-1.24%2B-blue)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/BlakeLiAFK/akshare.svg)](https://pkg.go.dev/github.com/BlakeLiAFK/akshare)
[![MIT License](https://img.shields.io/badge/license-MIT-blue)](https://github.com/BlakeLiAFK/akshare/blob/master/LICENSE)
[![akshare](https://img.shields.io/badge/Data%20Science-AKShare-green)](https://github.com/akfamily/akshare)

## 概述

[AKShare](https://github.com/akfamily/akshare) 的 Go 语言实现版本，提供简单易用的金融数据接口。

**Write less, get more!**

- 原始 Python 版本: [AKShare](https://github.com/akfamily/akshare)
- 官方文档: [中文文档](https://akshare.akfamily.xyz/)

## 安装

### 要求

- Go 1.24.0 或更高版本

### 使用 go get 安装

```bash
go get github.com/BlakeLiAFK/akshare
```

### 使用 go mod

在项目中添加依赖：

```bash
go mod init your-project
go get github.com/BlakeLiAFK/akshare
```

## 快速开始

### 获取股票历史数据

```go
package main

import (
    "fmt"
    "github.com/BlakeLiAFK/akshare/stock"
)

func main() {
    // 获取平安银行(000001)的历史行情数据
    df, err := stock.StockZhAHist(
        "000001",           // 股票代码
        "daily",            // 周期: daily, weekly, monthly
        "20230101",         // 开始日期
        "20231231",         // 结束日期
        "qfq",              // 复权类型: qfq(前复权), hfq(后复权), ""(不复权)
    )
    if err != nil {
        panic(err)
    }

    fmt.Println(df)
}
```

### 获取实时行情

```go
package main

import (
    "fmt"
    "github.com/BlakeLiAFK/akshare/stock"
)

func main() {
    // 获取沪深A股实时行情
    df, err := stock.StockZhASpotEm()
    if err != nil {
        panic(err)
    }

    fmt.Println(df)
}
```

## 主要模块

本项目包含以下数据模块：

| 模块 | 说明 | 接口数量 |
|-----|------|---------|
| `stock` | 股票数据 | 128 |
| `stock_feature` | 股票特色数据 | 207 |
| `stock_fundamental` | 股票基本面 | 56 |
| `fund` | 基金数据 | 84 |
| `futures` | 期货数据 | 85 |
| `futures_derivative` | 期货衍生 | 15 |
| `bond` | 债券数据 | 42 |
| `index` | 指数数据 | 95 |
| `option` | 期权数据 | 52 |
| `economic` | 宏观经济 | 230 |
| `forex` | 外汇数据 | 2 |
| `crypto` | 加密货币 | 2 |
| `air` | 空气质量 | 9 |
| 其他模块 | ... | ... |

**总计: 1154+ 数据接口**

## 文档与贡献

- [Go 接口索引](docs/README.md) · [维护说明](docs/maintenance.md)
- [报告问题](https://github.com/BlakeLiAFK/akshare/issues)：请附函数名、入参和错误信息。

## 许可证

代码采用 [MIT](LICENSE)。第三方数据受各数据源条款约束，不随代码授权。
