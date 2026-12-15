// 看板高频排序用的「列使用次数」：新建/勾选/修改/删除任务时 +1，纯浏览不计数。
// 计数只存本机 localStorage，不上传、不参与同步。
import { ref } from "vue";

const USAGE_KEY = "tf.listUsage";

function readUsage(): Record<string, number> {
  try {
    const raw = localStorage.getItem(USAGE_KEY);
    const parsed = raw ? (JSON.parse(raw) as unknown) : {};
    if (!parsed || typeof parsed !== "object") return {};
    const out: Record<string, number> = {};
    for (const [key, value] of Object.entries(parsed as Record<string, unknown>)) {
      if (typeof value === "number" && Number.isFinite(value)) out[key] = value;
    }
    return out;
  } catch {
    return {};
  }
}

export const listUsage = ref<Record<string, number>>(readUsage());

// 给某一列（清单/分组/标签列的 key）加一次使用次数
export function bumpUsage(key: string) {
  if (!key) return;
  listUsage.value = { ...listUsage.value, [key]: (listUsage.value[key] ?? 0) + 1 };
  try {
    localStorage.setItem(USAGE_KEY, JSON.stringify(listUsage.value));
  } catch {
    // 忽略写入失败（隐私模式等）
  }
}
