# TREE_MAP · frontend/src/utils

> 覆盖前端工具函数与单测。修改影响多个页面的日期、格式化与输入解析。

frontend/src/utils/date.ts —— 日期工具：格式化、相对时间、周起始与日期区间（影响全局日期展示）
frontend/src/utils/format.ts —— 数字/时长/百分比格式化（影响统计与专注展示）
frontend/src/utils/holidays.ts —— 中国法定节假日与调休数据（影响日历标注）
frontend/src/utils/lunar.ts —— 农历与节气换算（影响日历农历显示）
frontend/src/utils/inputs.ts —— 日期/时间输入值构造与规范化（影响任务排期表单）
frontend/src/utils/markdown.ts —— 轻量 Markdown 渲染与转义（影响任务备注显示）
frontend/src/utils/nl.ts —— 自然语言解析：日期、时间、标签与优先级（影响快速添加）（关联 FLOW_ID：TASK_CREATE_001）
frontend/src/utils/repeat.ts —— 重复规则的前端构造与文案（影响任务重复设置）（关联 FLOW_ID：TASK_REPEAT_001）
frontend/src/utils/date.test.ts —— 日期工具单元测试（影响回归保护）
frontend/src/utils/nl.test.ts —— 自然语言解析单元测试（影响回归保护）
frontend/src/utils/smartList.ts —— 智能清单规则解析与查询合并，影响筛选语义（关联 FLOW_ID：SMART_LIST_001）
frontend/src/utils/smartList.test.ts —— 智能清单规则与查询合并单测，影响筛选回归
frontend/src/utils/boardSearch.ts —— 看板搜索纯逻辑：看板列标题→任务标题→任务正文分层匹配、多选范围、正文去子任务标记、高亮切片（影响 BOARD_SEARCH_001）
frontend/src/utils/boardSearch.test.ts —— 看板搜索分层/多选/高亮纯逻辑单测（影响搜索回归）
frontend/src/utils/boardColumnLabel.ts —— 看板列显示标题（date/priority key 五语翻译），BoardColumn 与 BoardView 搜索共用（影响看板列头与搜索）
frontend/src/utils/errors.ts —— 可本地化错误码（LocalizedError，影响 Web/桌面错误文案与 i18n）
frontend/src/utils/errors.test.ts —— 错误码本地化映射单测（影响 Web 错误文案回归）
