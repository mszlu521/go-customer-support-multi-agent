# Go 智能客服与导购实战：源码对照

这个仓库保存课程完成后的 Go 项目代码，用来和自己逐步完成的项目对照。课程正文是学习入口；建议先按正文写出代码，再查看这里的最终版本。

## 环境

- Go 1.24 或更新版本
- 模型服务兼容 OpenAI Chat Completions 请求格式
- 商品、库存和订单数据均为本地合成数据

## 检查项目

在仓库目录运行：

```sh
gofmt -w *.go
go test -count=1 ./...
go vet ./...
go mod verify
```

## 运行客服流程

`AI_BASE_URL` 填到服务的 `/v1` 路径；程序会请求 `/chat/completions`。需要鉴权的服务设置 `AI_API_KEY`。密钥不要写入源码或提交到仓库。

Windows PowerShell：

```powershell
$env:AI_BASE_URL = 'http://localhost:8000/v1'
$env:AI_MODEL = 'your-model-name'
$env:AI_HANDOFF_PATH = '.\human-handoff.jsonl'
go run . ask s-1 "KB-100 还有现货吗"
```

macOS/Linux：

```sh
export AI_BASE_URL='http://localhost:8000/v1'
export AI_MODEL='your-model-name'
export AI_HANDOFF_PATH='./human-handoff.jsonl'
go run . ask s-1 "KB-100 还有现货吗"
```

如果模型请求失败、意图无法确认、订单校验不通过，程序会停止自动答复，并把复核记录追加到 `human-handoff.jsonl`。该文件只保存会话标识、处理状态和复核原因，不保存聊天原文，也不会自动通知客服人员。

## 项目边界

示例用来练习模型调用、受限工具执行、对象授权和人工复核记录。它没有接入真实登录系统、电商库存、订单、客服工作台或通知服务，不能直接用于处理真实顾客请求。
