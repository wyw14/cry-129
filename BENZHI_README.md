基于 Go 实现的 PulpFlow 项目，一款制浆联控服务，协调蒸煮、洗涤、漂白与黑液回收的状态和工艺证据。

服务默认监听 `127.0.0.1:21229`，运行数据写入 `data`。通过 `PULPFLOW_ADDR` 和 `PULPFLOW_DATA` 可覆盖这两个位置。

离线构建使用 `go build -mod=vendor ./...`。启动后可访问 `/healthz`，业务状态通过 `/api/campaigns`、`/api/operations`、`/api/equipment`、`/api/interlocks` 和 `/api/incidents` 查询。
