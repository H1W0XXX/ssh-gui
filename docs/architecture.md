# SSH GUI 架构

- 前端：原生 HTML + JS + CSS，多页面，默认中文与浅色模式。
- 路由层：`internal/httpapi`
- 业务层：`internal/hostmgr`、`internal/fsx`、`internal/dockerx`、`internal/metrics`、`internal/tunnelx`
- 远端执行层：`internal/execx`、`internal/sshcore`
- 扩展预留：`internal/containerfs`、`internal/syncx`、`internal/jobs`
