# 安全策略

## 支持的版本

安全修复仅面向[最新发布版本](https://github.com/chenph-dev/NextOpsX/releases/latest)，请先在最新版本上确认问题是否仍然存在。

## 报告漏洞

**请不要在公开 Issue 中报告安全问题。**

请通过 GitHub 私密漏洞报告提交：

1. 打开仓库 **Security** 标签页
2. 点击 **Report a vulnerability**
3. 或直接访问：<https://github.com/chenph-dev/NextOpsX/security/advisories/new>

报告中请尽量包含：

- 受影响的版本、操作系统与安装方式（`.deb` / `.flatpak` / 安装包 / 源码运行）
- 复现步骤或概念验证
- 影响说明（例如凭据泄露、命令审批绕过、更新校验绕过）
- 相关日志或截图，但请先移除真实主机地址、用户名、密钥和密码

## 重点关注范围

- 凭据与主密钥的存储、加密与回退逻辑（AES-256-GCM、系统 keyring、`master.key`）
- 自动更新的签名校验与替换流程
- 智能运维的命令、计划与技能脚本审批机制
- SSH / SFTP / WinRM / 数据库 / Redis / Elasticsearch 的连接与命令执行边界
- 本地数据目录权限与 SQLite 数据安全

## 处理方式

维护者会在私密报告中确认收到并评估影响；修复发布前请勿公开披露细节。修复完成后会在 Release Notes 中致谢（如你希望署名）。
