# ui 目录职责

分层组织，功能维度只出现在 `views/` 下一级。

```text
ui/
  shell/          窗口骨架：唯一组合根（Shell、页签、布局拖拽、快捷键、协议路由）
  views/<feature> 纯功能画面：hosts / terminal / sftp / editor / ai / settings / db / redis / es / winrm
  state/          ViewModel：State、动作、调用 service、把结果投递回 UI 线程
  components/     跨功能复用控件：状态文本、图标按钮、终端输出、查询结果网格
  primitives/     与业务无关的渲染原语：
    ansi/           ANSI SGR 解析（不含配色）
    markdown/      原生 Markdown 渲染
    text/          文本截断、日志尾部裁剪
  theme/          唯一视觉出口：主题构建、跟随系统偏好、界面缩放、终端配色
  assets/         内嵌资源：icons/（UI 图形 SVG）、protocols/（协议与品牌图标）
```

## 依赖方向

```text
shell → views/* → components → primitives / theme / assets
views/* → state
```

- `shell` 是唯一组合根，只有它可以导入多个 `views/*`。
- `state` 不依赖任何 `ui/*` 渲染包。
- `components` 不依赖 `state`，只接收参数（如 `*ui.ListState`、`*dbexec.Result`）。
- `theme`、`primitives`、`assets` 是叶子包。

## 新增代码放哪

| 改动内容 | 位置 |
|---|---|
| 新协议/新功能面板 | `views/<feature>/` |
| 两个以上画面共用的控件 | `components/` |
| 只涉及主题、颜色、字号、间距 | `theme/` |
| 需要状态、调 service、后台任务 | `state/` |
| 纯格式解析，不依赖 `State` | `primitives/` |
| 图标资源 | `assets/icons/`（UI 图形）或 `assets/protocols/`（协议/品牌） |
| 展示用纯格式化（如单元格转文本） | 优先放 `domain/*` 纯函数，供 `state` 与 `components` 共用 |

## 约束

- `views/**` 只能导入 `ui/theme`、`ui/components`、`ui/primitives/*`、`ui/state`、`ui/assets`、`i18n`。
- `views/**` 对 `store/*`、`domain/*`、`agent/*` 只允许使用纯数据类型和常量，不调用其行为函数（读写、连接、启动等）。
- 渲染层不直接发起 I/O；阻塞工作由 `state` 调用 `service/*` 并在完成后回投。
- 视图通过 `theme.TextCaption/TextSmall/TextBodySmall/TextBody/TextLabel/...` 取语义字号，
  通过 `theme.ControlHeightValue()/Radius*/Overlay/Shadow*` 取共享尺寸与浮层样式，
  通过 `ui.Theme` 或 `theme.Terminal*` 取颜色，不硬编码样式值。
- 按钮、图标按钮、表单行、卡片、设置行、对话框、空状态、提示条等通用控件必须使用
  `ui/components`，不要在各 `views/*` 中重复实现；需要新的通用控件时先落到
  `ui/components/` 并补测试。
