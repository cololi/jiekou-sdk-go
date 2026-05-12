# 贡献指南

感谢你愿意改进 `jiekou-go`。本文档说明把变更合入主干的流程与约定。

## 构建与测试

```bash
go build ./...     # 编译 SDK 与全部 example
make test          # go test ./... -race -count=1
make vet           # go vet ./...
make lint          # golangci-lint run ./...(安装见 https://golangci-lint.run)
```

SDK 零非标准库依赖,这条约束需要保持。

集成测试用 `integration` build tag 隔离,需要真实的 `JIEKOU_API_KEY`。它们不在默认 `go test` 里执行,CI 也只跑单元套件。

```bash
JIEKOU_API_KEY=sk-... make test-integration
# 部分按需开启的端到端用例:
JIEKOU_API_KEY=sk-... JIEKOU_TEST_VIDEO=1 go test -tags=integration ./pkg/video/...
JIEKOU_API_KEY=sk-... JIEKOU_TEST_MIDJOURNEY=1 go test -tags=integration ./pkg/image/...
```

## 提交信息

推荐(非强制)Conventional Commits 风格:

```
feat(llm): 增加 tool_choice 便捷构造
fix(client): 仅在还有重试机会时重试网络错误
docs(readme): 更新安装片段
```

## Pull Request

提 PR 前请自查:

- [ ] `go vet ./...` 通过
- [ ] `golangci-lint run ./...` 通过
- [ ] 行为变化对应补/改了测试
- [ ] `CHANGELOG.md` 的 `[Unreleased]` 下加了一条说明
- [ ] 没有引入新的外部依赖(SDK 仅限标准库)

## 许可证

提交贡献即表示你同意以本项目的 MIT 许可证授权。详见 `LICENSE`。
