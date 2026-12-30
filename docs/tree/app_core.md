# TREE_MAP · app/core

> 覆盖 `app/core/`：跨模块共享运行时能力。修改影响服务与前端的事件广播。

app/core/hub.go —— 运行时事件中枢：向前端广播数据变更与跳转；含 app:before-hide / app:hide-ready 隐藏前复位握手事件（影响全前端刷新与窗口隐藏）
