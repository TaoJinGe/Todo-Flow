# TREE_MAP · frontend/src/components/board

> 覆盖看板视图组件。修改影响看板列、卡片与跨列拖拽。

frontend/src/components/board/BoardView.vue —— 看板容器：按分组维度生成列并处理拖放落点；主页面固定 groupBy=list（一列一清单）；「添加分组」点击后原地变输入框；空白区域按住可拖动平移、底部横向滚动条按需显示；顶部搜索的多范围匹配/列标题定位/点击外部清空，输入法组合与 600ms 防抖后定位（Enter 立即），正文命中只高亮任务卡不打开详情，隐藏前收到 app:before-hide（ui.boardResetNonce）按 window.resetBoardOnShow 复位看板滚动和搜索状态，等双帧完成后再隐藏（关联 FLOW_ID：BOARD_LOAD_001、BOARD_DRAG_001、BOARD_SECTION_001、BOARD_PAN_001、BOARD_SEARCH_001、WINDOW_TOGGLE_001）
frontend/src/components/board/BoardColumn.vue —— 单列容器：列头（点击标题原地改名、••• 菜单删除；标题弹性占满剩余宽度、仅超出整列才省略，标题行右侧“+”已移除 v0.2.67；看板列标题搜索命中时高亮片段）、添加任务固定在列体第一行、活动任务卡片，并把已完成任务折叠在列底部；任务/正文命中时给当前 TaskCard 传 search-active 使其显示搜索命中框（影响看板列）（关联 FLOW_ID：BOARD_QUICK_ADD_001、BOARD_SECTION_001、BOARD_SEARCH_001）
frontend/src/components/board/BoardColumnMenu.vue —— 列右键/⋯ 菜单：Teleport 到 body 的 fixed 菜单，视口夹取，整套看板同一时刻只开一个（关联 FLOW_ID：BOARD_MENU_001）
app/platform/autostart.go —— 开机自启与静默启动（--silent）；autostart_windows.go 写 HKCU Run 注册表项；autostart_other.go 为非 Windows 占位（关联 FLOW_ID：APP_STARTUP_001）
- 列滚动提示：`markScrolling()` 忽略 Shift+滚轮，普通滚轮 500ms 后淡出（v0.2.43）
frontend/src/components/board/BoardSearch.vue —— 看板顶部搜索条：搜索框右侧的「看板 / 任务 / 正文」三个多选筛选按钮、输入法组合期间不提交、停止输入后由 BoardView 600ms 防抖定位（Enter 立即）、显示“当前/总数”、上一条/下一条/第一条；逻辑与命中高亮由 BoardView 负责（关联 FLOW_ID：BOARD_SEARCH_001）
- 列内快速添加：`textarea` 随内容自动增高，Enter 提交、Shift+Enter 换行（v0.2.47）
- 看板单列滚动规则：捕获阶段监听 `.col-body` 的 `scroll` 与 `.column` 的 `pointerdown`，把其余列 `scrollTop` 归零（v0.2.52）
- 列滚动条自绘：`.col-body-wrap` + `.col-scrollbar > .thumb`（容器 pointer-events:none，仅滑块可交互），原生滚动条已禁用（v0.2.57）
