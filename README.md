# 企业级功能开关与动态配置服务

纯Go实现的功能开关和动态配置服务，默认使用内存存储，接口保留了PostgreSQL/Redis等外部依赖的替换边界，便于本地快速运行和生产化接入。支持项目与环境、布尔/字符串/整数/JSON开关、版本草稿、标签规则、百分比灰度、时间窗口、发布、回滚、批量读取、ETag缓存协商、结构化日志、健康检查、就绪检查和Prometheus指标。

## 运行

需要Go 1.22或更高版本：

```bash
go test ./...
go run ./cmd/feature-config-service
```

默认监听 `:8083`。可通过 `FEATURE_CONFIG_HTTP_ADDR`、`FEATURE_CONFIG_ENVIRONMENT` 和 `FEATURE_CONFIG_SHUTDOWN_SECONDS` 覆盖配置。`configs/config.yaml`提供配置示例；SQL迁移位于`migrations`，Docker文件位于`deploy`。

## 控制台

服务启动后访问 `http://127.0.0.1:8083/` 即可打开零依赖运维控制台。页面可以检查服务、管理环境和功能开关，并调用实时求值接口；也可以修改 API 地址来连接其他实例。

## API流程

```bash
curl -X POST localhost:8083/v1/projects -H 'Content-Type: application/json' -d '{"id":"demo","name":"Demo"}'
curl -X POST localhost:8083/v1/environments -H 'Content-Type: application/json' -d '{"id":"dev","project_id":"demo","name":"Development"}'
curl -X POST localhost:8083/v1/flags -H 'Content-Type: application/json' -d '{"id":"welcome","project_id":"demo","environment_id":"dev","key":"welcome","type":"boolean","default_value":false}'
curl -X POST localhost:8083/v1/flags/welcome/versions -H 'Content-Type: application/json' -d '{"value":true,"rules":[{"id":"beta","priority":1,"tags":{"cohort":"beta"},"value":true}]}'
curl -X POST localhost:8083/v1/flags/welcome/publish -H 'Content-Type: application/json' -d '{"version":1,"environment_id":"dev"}'
curl -X POST localhost:8083/v1/evaluate -H 'Content-Type: application/json' -d '{"flag_id":"welcome","subject_id":"u-1","tags":{"cohort":"beta"}}'
curl -X POST localhost:8083/v1/flags/welcome/rollback -H 'Content-Type: application/json' -d '{"version":1,"environment_id":"dev"}'
```

版本发布后会失效热点缓存；读取接口返回版本号和ETag，可使用`If-None-Match`获得304响应。服务收到SIGINT/SIGTERM后停止接收新请求，并在超时窗口内优雅关闭。

## 目录

`cmd`为启动入口，`internal/domain`为纯领域模型和规则求值，`internal/application`为用例，`internal/adapter`为HTTP和缓存适配器，`internal/infrastructure`为配置、日志、指标和仓储实现，`api`为OpenAPI，`migrations`为数据库迁移，`deploy`和`scripts`提供部署与校验辅助。
