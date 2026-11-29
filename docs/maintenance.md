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

内置客户端的 `SetProxy`、`SetGlobalProxy` 和 `SetTimeout` 可与请求并发使用。调整配置后，新请求采用新配置，已开始的请求继续使用原设置。旧分页函数的超时只用于该次分页，不会重设全局超时。

`WithProxy` 仍是进程全局的临时覆盖，不是 goroutine 隔离。并发任务需要不同配置时，使用 `utils.NewHTTPClient(utils.HTTPClientOptions{...})` 创建自己的客户端。返回的 Resty 客户端请在并发使用前配置完成。它用于调用方自行发起的 HTTP 请求；现有包级数据函数不会自动使用它。

旧的 `utils.HTTPClient` 指针仅保留为启动时的自定义客户端入口。不要在请求进行时直接替换或修改它；全局配置函数不会改写自定义客户端。
