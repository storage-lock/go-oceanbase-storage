# Changelog

## v0.1.4
_发布日期：2027-01-01_

- test: `health_test.go` 连真实 MariaDB（OceanBase 兼容 MySQL 协议，按矩阵约定复用实例）覆盖健康 / 连接管理器 Shutdown 后 / 零值三条路径。
- ci: workflow 改用 `go-version-file` 读取 go.mod 的 Go 版本，不再写死 1.23/1.25

## v0.1.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.2
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.1
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace

## v0.1.2
_发布日期：2026-12-30_

### 测试

- 临时探针 zz_* 转正为正式回归测试

