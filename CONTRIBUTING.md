# Contributing | 贡献指南

## 中文

欢迎提交规则、测试 Fixture、文档和兼容性改进。

提交前请运行：

```bash
GOWORK=off gofmt -w $(git ls-files '*.go')
GOWORK=off go vet ./...
GOWORK=off go test ./...
```

规则贡献需要包含正常、异常、边界和缺失证据样本。禁止加入任意 Shell 执行、自动修复、真实凭据、真实用户数据或内部环境信息。

## English

Contributions are welcome for rules, test fixtures, documentation, and compatibility improvements.

Before opening a pull request, run:

```bash
GOWORK=off gofmt -w $(git ls-files '*.go')
GOWORK=off go vet ./...
GOWORK=off go test ./...
```

Rule contributions should include normal, abnormal, boundary, and missing-evidence fixtures. Do not add arbitrary shell execution, automated remediation, real credentials, real user data, or private environment details.
