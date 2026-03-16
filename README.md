# MPV Platform (MVP)

一个最小可运行的 IoT 平台骨架（类似涂鸦/ThingBoard 的 MVP 版本）。

## 功能
- TCP JSON Line 设备接入
- 设备状态缓存与在线状态
- 阈值规则引擎
- HTTP 管理接口（健康检查、设备查询、规则新增）
- expvar 指标

## 运行
```bash
go run ./cmd/mpv-platform
```

## 快速测试
发送设备消息（新终端）：
```bash
printf '{"device_id":"dev-1","timestamp":1730000000000,"metrics":{"temp":85}}\n' | nc 127.0.0.1 18830
```

查询状态：
```bash
curl http://127.0.0.1:8080/devices/dev-1
```

## 环境变量
- `MPV_HTTP_ADDR` 默认 `:8080`
- `MPV_TCP_ADDR` 默认 `:18830`
- `MPV_WORKERS` 默认 `2 * CPU`
- `MPV_QUEUE_SIZE` 默认 `200000`
- `MPV_MAX_LINE_BYTES` 默认 `65536`
