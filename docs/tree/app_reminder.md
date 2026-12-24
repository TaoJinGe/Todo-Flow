# TREE_MAP · app/reminder

> 覆盖 `app/reminder/`：本地提醒调度。修改影响提醒触达时机与去重。

app/reminder/scheduler.go —— 定时轮询任务提醒、逾期提醒、每日摘要与习惯提醒，推送事件到前端（影响提醒与通知）（关联 FLOW_ID：REMINDER_FIRE_001、REMINDER_OVERDUE_001、REMINDER_DIGEST_001、REMINDER_HABIT_001）
app/reminder/notification_text.go —— 逾期/摘要通知文案与任务查询：标题（逾期任务/今日待办）、最多 3 条任务标题 + “另有 N 条”、hideContent 脱敏（影响 REMINDER_OVERDUE_001、REMINDER_DIGEST_001）
app/reminder/scheduler_test.go —— 提醒调度测试：触发时机、去重、摘要生成与逾期/摘要通知正文含具体任务标题（影响回归保护）
