# TangSengDaoDaoServerLib

唐僧叨叨服务端通用库，为业务模块提供配置与上下文、模块生命周期、服务装配、消息模型和基础工具。它是 Go 依赖库，没有独立的业务 API 部署入口。

## 环境与使用

- Go 兼容版本以 [go.mod](go.mod) 为准，当前声明为 Go 1.20。
- Go module 路径为 `github.com/TangSengDaoDao/TangSengDaoDaoServerLib`。
- 在 jsIM 工作区中，Server 使用的库来源以 `TangSengDaoDaoServer/go.mod` 中的 `require` / `replace` 为准。当前 Server 固定到远程 fork 版本，不会自动引用这个相邻目录；只修改本目录不代表 Server 已使用修改。
- 按改动运行对应 package 的测试；数据库、Redis 等外部依赖由相关测试自身约束，不默认连接生产环境。

## 代码入口

| 目录 | 内容 |
| --- | --- |
| `config/` | 配置、上下文及消息等公共能力 |
| `module/`、`server/` | 模块接口和服务装配 |
| `common/`、`model/`、`pkg/` | 公共模型与工具 |
| `testutil/` | 测试辅助 |
| `pkg/wkhook/` | Webhook gRPC 协议与生成代码，见 [生成说明](pkg/wkhook/README.md) |

## 许可证

使用 Apache 2.0 许可证，详见 [LICENSE](LICENSE)。



## WuKongIM v3 持久 CMD

目标服务端须支持批量 `/message/cmd/bind`、`/message/cmd/unbind`，再启用：

```yaml
wukongIM:
  v3ExplicitCMDBindings: true
  v3SystemUID: "____system" # 必须与 IM 的 api.system_uid 一致
  cmdSyncAPIURL: "http://wk-node101:5001" # 固定单个进程，同步与确认必须使用同一地址
```

默认关闭，保留 v2 调用方式。启用前先按当前权限补齐已有群成员的 CMD 绑定；绑定从当前尾部之后生效，不会恢复此前未绑定的命令。新建群、添加成员成功后绑定，移除成功后解绑；错误返回给调用方重试。群命令发送不重复扫描或写入全体成员。订阅 `Reset != 0` 必须改为明确的成员移除和添加，避免遗留旧绑定。

持久单聊及定向 CMD 在发送前完成绑定。定向接收者列表最多 1000 项，不能拆分后仍向原范围发送；完整请求体上限 256 KiB。临时 CMD 与普通消息不写绑定。群成员批次按 1000 项拆分，跨 Slot 或跨批次失败可以部分完成，必须重试整个操作后再发送依赖它的 CMD。

`cmdSyncAPIURL` 可独立于其他 IM 请求固定到单一节点。该节点故障时应让同步失败并在恢复后重拉；不能将确认静默转到另一进程。配置为空时沿用 `apiURL`，因此该地址本身必须保持进程亲和。
