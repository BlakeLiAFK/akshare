# 数据接口维护

## 判断结果

- 网络或非 2xx HTTP 响应属于失败，调用者可用 `errors.As` 提取 `*utils.HTTPStatusError`。
- 合法的空数据与错误不同。不要把缺字段、无效数字、HTTP 错误、分页中断或已停发的序列替换为示例数据或默认价格。
- 股指期权 QVIX 分时的 `IndexOption300indexMinQvix`、`IndexOption1000indexMinQvix`、`IndexOption50indexMinQvix` 返回 `index.ErrQVIXDiscontinued`。旧的日线历史接口保留。
- 以下历史入口原本没有真实解析器；目前保留函数签名、明确报 `utils.ErrEndpointUnavailable`：`OptionFinanceSSE`、`OptionFinanceSZSE`、`OptionFinanceDaily`、`OptionFinanceSinaDetail`、`OptionFinanceSinaChain`、`OptionFinanceSinaVolatility`、`StockInfoSzDelist`、`StockInfoSzChangeName`、`StockInfoSzNameCode`、`StockHkFhpxThs`。这不代表对应数据源已经停服。

## 验证与发布

1. 本地运行 `go test ./... -run '^TestMaintenance' -count=1` 及 `go test ./utils -count=1`。
2. 按需为真实数据源执行少量检查，校对标的、日期范围、成交量单位、分页完整性。不要把空响应或 429 当作接口已停服。
3. 兼容性变更应记录在发布说明中。仅在核心检查通过后发布语义化版本；发布前独立核对附带数据的分发许可。

## 并发使用

请在启动并发请求之前设置全局代理和超时。运行中不要并发调用 `SetProxy`、`SetGlobalProxy`、`SetTimeout`，也不要替换或修改全局 `HTTPClient`。`WithProxy` 修改的是进程全局配置，不是某个 goroutine 的独立作用域。
