const COLUMN_LABEL_KEYS: Record<string, string> = {
  overdue: "common.overdue",
  today: "common.today",
  tomorrow: "common.tomorrow",
  next7: "nav.next7",
  later: "common.more",
  none: "common.none",
  "5": "task.priorityHigh",
  "3": "task.priorityMedium",
  "1": "task.priorityLow",
  "0": "task.priorityNone",
  all: "common.all",
  ungrouped: "board.ungrouped",
};

/** 看板列显示标题：把后端的分组 key 翻译成界面实际显示的列标题。 */
export function boardColumnLabel(rawLabel: string, translate: (key: string) => string): string {
  const key = COLUMN_LABEL_KEYS[rawLabel];
  return key ? translate(key) : rawLabel;
}
