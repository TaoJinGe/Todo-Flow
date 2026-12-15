**简体中文** · [English](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.en.md) · [Español](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.es.md) · [繁體中文](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.zh-TW.md) · [日本語](https://github.com/TaoJinGe/todo-flow/blob/v0.2.54/docs/releases/v0.2.54/README.ja.md)

# Todo Flow v0.2.54

安装程序默认装到 **D 盘**（`D:\Program Files (x86)\Todo Flow`）；没有 D 盘（或 D 盘是光驱/无介质）时自动回退到 C 盘原目录。

## 优化改进

- **默认安装目录改为 D 盘**：首次安装时，如果检测到 **D 盘是可用的固定磁盘**，默认目录为 `D:\Program Files (x86)\Todo Flow`。
- **智能回退**：没有 D 盘、D 盘是光驱或未插入介质时，自动回退到 `C:\Program Files (x86)\Todo Flow`，不会因为盘符不存在而安装失败。
- **判断方式**：用 `GetDriveTypeW("D:\\")` 判断驱动器类型（`3` = 固定磁盘才采用），比"根目录有没有文件"更准，空的 D 盘也能识别。
- **仍可自选**：安装向导第二页可以直接点「浏览」选到 C 盘或任意目录；只有想换位置的用户才需要点。
- **升级沿用旧路径**：已安装过的机器会从注册表 `InstallLocation` 读取上次目录，不会被强制迁移到 D 盘。

## 下载地址

| 平台 | 类型 | 下载 |
| --- | --- | --- |
| Windows x64 | **推荐**：安装版（NSIS） | [todoflow-0.2.54-windows-amd64-setup.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64-setup.exe) |
| Windows x64 | 绿色免安装版（zip） | [todoflow-0.2.54-windows-amd64.zip](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-0.2.54-windows-amd64.zip) |
| 服务端 | Windows x64 | [todoflow-server-windows-amd64.exe](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-windows-amd64.exe) |
| 服务端 | Linux x64 | [todoflow-server-linux-amd64](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/todoflow-server-linux-amd64) |
| 校验 | SHA-256 清单 | [SHA256SUMS.txt](https://github.com/TaoJinGe/todo-flow/releases/download/v0.2.54/SHA256SUMS.txt) |

## 安装说明

1. 运行 `todoflow-0.2.54-windows-amd64-setup.exe`，UAC 提示选「是」。
2. 安装目录页默认显示 `D:\Program Files (x86)\Todo Flow`（有 D 盘时）或 `C:\Program Files (x86)\Todo Flow`（无 D 盘时）。
3. 想装到别处点右侧「浏览」选择即可。
4. 静默安装：`todoflow-0.2.54-windows-amd64-setup.exe /S`（会用默认目录）。

## 更新说明

- 从 v0.2.53 及更早版本升级：沿用上次安装目录，数据不受影响。
- 只改安装目录默认值，应用本体、数据结构与同步协议未变。
- 本版本**未配置更新签名密钥**，客户端会如实显示为未签名，仅校验 SHA-256。

## 安全提示

- 所有附件均为本机原生构建，`SHA256SUMS.txt` 覆盖全部附件。
- 安装包**未做代码签名**，SmartScreen 可能提示未知发布者，请核对哈希后再运行。

## 验证范围

- 无 D 盘回退：本机 D 盘为空光驱（`GetDriveType` = 5），静默安装后注册表 `InstallLocation = C:\Program Files (x86)\Todo Flow`，文件写入成功。
- D 盘分支：把判定盘符临时改为 C 盘、目标改为 `C:\Temp\tfD\Todo Flow` 后重新打包并静默安装，注册表记录 `C:\Temp\tfD\Todo Flow`、`todoflow.exe` 存在 —— 证明"固定磁盘 → 自定义目录"分支可执行。
  （本机没有真实固定 D 盘，因此 D 盘本身未被真机验证。）
- 两次测试安装均已用自带卸载器静默卸载，临时目录与临时脚本已删除。
- `gofmt`、`go vet`、`go test ./app/...`、`vue-tsc`、67 个 vitest 用例、前端生产构建全部通过；云端 CI 五个 job 全绿。
- **未验证**：真实双硬盘（C + D）机器上的默认路径；代码签名、Docker、macOS/Linux/ARM64 实机。

[返回 Release 页面](https://github.com/TaoJinGe/todo-flow/releases/tag/v0.2.54)
