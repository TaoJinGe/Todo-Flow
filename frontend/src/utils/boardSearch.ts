import { stripMarks } from "./bodyDoc";

export type BoardSearchScope = "column" | "task" | "body";
export type BoardSearchScopes = Record<BoardSearchScope, boolean>;

export interface BoardSearchTask {
  id: string;
  title?: string;
  notes?: string;
}

export interface BoardSearchColumn {
  key: string;
  label: string;
  tasks?: BoardSearchTask[];
}

export interface BoardSearchMatch {
  columnKey: string;
  taskId: string;
  field: BoardSearchScope;
}

export interface HighlightSegment {
  text: string;
  hit: boolean;
}

/** 看板搜索固定优先级顺序：看板列标题 → 任务标题 → 任务正文。 */
export const BOARD_SEARCH_SCOPES: BoardSearchScope[] = ["column", "task", "body"];

export function emptyBoardSearchScopes(): BoardSearchScopes {
  return { column: false, task: false, body: false };
}

export function hasBoardSearchScope(scopes: BoardSearchScopes): boolean {
  return scopes.column || scopes.task || scopes.body;
}

/**
 * 生成看板搜索结果。先枚举所有列标题命中，再枚举任务标题命中，最后枚举
 * 任务正文（去子任务标记后）命中；同层保持传入列与任务的现有顺序。
 */
export function buildBoardSearchMatches(
  query: string,
  scopes: BoardSearchScopes,
  columns: BoardSearchColumn[],
): BoardSearchMatch[] {
  const q = query.trim().toLowerCase();
  if (!q) return [];
  const out: BoardSearchMatch[] = [];
  if (scopes.column) {
    for (const column of columns) {
      if ((column.label || "").toLowerCase().includes(q)) {
        out.push({ columnKey: column.key, taskId: "", field: "column" });
      }
    }
  }
  if (scopes.task) {
    for (const column of columns) {
      for (const task of column.tasks ?? []) {
        if ((task.title || "").toLowerCase().includes(q)) {
          out.push({ columnKey: column.key, taskId: task.id, field: "task" });
        }
      }
    }
  }
  if (scopes.body) {
    for (const column of columns) {
      for (const task of column.tasks ?? []) {
        if (stripMarks(task.notes || "").toLowerCase().includes(q)) {
          out.push({ columnKey: column.key, taskId: task.id, field: "body" });
        }
      }
    }
  }
  return out;
}

/** 按搜索词切分高亮片段（大小写不敏感，返回原文本）。 */
export function splitHighlight(text: string, term: string): HighlightSegment[] {
  const source = text ?? "";
  const needle = (term ?? "").trim().toLowerCase();
  if (!source) return [];
  if (!needle) return [{ text: source, hit: false }];
  const haystack = source.toLowerCase();
  const out: HighlightSegment[] = [];
  let cursor = 0;
  while (cursor < source.length) {
    const index = haystack.indexOf(needle, cursor);
    if (index < 0) {
      out.push({ text: source.slice(cursor), hit: false });
      break;
    }
    if (index > cursor) out.push({ text: source.slice(cursor, index), hit: false });
    out.push({ text: source.slice(index, index + needle.length), hit: true });
    cursor = index + needle.length;
  }
  return out;
}
