**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.57/docs/releases/v0.2.57/README.ja.md)

# Todo Flow v0.2.57

点列与列之间的缝隙不再让整列跳位：滚动条换成自绘滑块，只有滑块本身可拖，缝隙区域可以正常左右拖看板。

## 问题修复

- **点空白缝隙时整列突然滚动**：列内用的是**原生滚动条**。原生滚动条即使把滑块设成透明，它的**轨道仍然接收点击**——你点在列右侧那条缝上，浏览器就按"点击轨道翻页"把整列滚了，同时把左右拖拽抢走了，于是只能找"底部有空白"的列才能拖。
  - 现在关掉原生滚动条（`scrollbar-width: none` + `::-webkit-scrollbar { display: none }`），换成**自绘滑块**；
  - 自绘滚动条的容器 `pointer-events: none`，**只有滑块（6px 宽）本身能受事件**，所以点在缝隙/轨道区域时事件直接穿到看板，正常进入左右拖动；
  - 滑块照旧：鼠标移到列上或滚动时出现，按住滑块可拖动（拖动时列跟着滚）。
- 顺带解决了"列内容宽度因预留滚动条槽位而抖动"的问题（去掉了 `scrollbar-gutter: stable`）。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.57-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.57-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-0.2.57-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.57/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.57-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录默认 `D:\Program Files (x86)\Todo Flow`（无 D 盘回退 C 盘）。
3. 想换位置点「浏览」。
4. 静默安装：`todoflow-0.2.57-windows-amd64-setup.exe /S`。

## 更新说明

- 从 v0.2.56 及更早版本升级：沿用原安装目录，数据不受影响。
- 只改列内滚动条实现与事件穿透，任务数据与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 原生滚动条已关闭：`.col-body` 计算样式 `scrollbar-width: none`。
- 自绘滑块：给一列塞入超高内容后 `.col-scrollbar` 出现、滑块高 257px（按比例）。
- 缝隙点击：在列与列之间的缝隙派发 `pointerdown`，命中 `.scroller`，进入看板拖动（`tf-panning`），该列 `scrollTop` **保持不变**。
- 滑块拖动：按住滑块向下移动 120px，列 `scrollTop` 变为 314，拖动结束后滑块仍在。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实鼠标在超大列表连续拖动的跟手感、触控板滚动手感；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.57)
