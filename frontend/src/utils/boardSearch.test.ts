import { describe, expect, it } from "vitest";
import {
  BOARD_SEARCH_SCOPES,
  buildBoardSearchMatches,
  emptyBoardSearchScopes,
  hasBoardSearchScope,
  splitHighlight,
} from "./boardSearch";

const columns = [
  {
    key: "list-venture",
    label: "创业",
    tasks: [
      { id: "t1", title: "创业计划", notes: "普通备注" },
      { id: "t2", title: "买菜", notes: "创业失败复盘" },
    ],
  },
  {
    key: "list-life",
    label: "生活",
    tasks: [{ id: "t3", title: "整理房间", notes: "创业" }],
  },
];

const all = { column: true, task: true, body: true };

describe("boardSearch", () => {
  it("没有查询词或没有勾选范围时不产生结果", () => {
    expect(buildBoardSearchMatches("", all, columns)).toEqual([]);
    expect(buildBoardSearchMatches("创业", emptyBoardSearchScopes(), columns)).toEqual([]);
    expect(hasBoardSearchScope(emptyBoardSearchScopes())).toBe(false);
    expect(hasBoardSearchScope({ ...emptyBoardSearchScopes(), body: true })).toBe(true);
  });

  it("多个范围同时勾选时按看板 → 任务 → 正文排序", () => {
    const matches = buildBoardSearchMatches("创业", all, columns);
    expect(matches.map((match) => match.field)).toEqual(["column", "task", "body", "body"]);
    expect(matches[0]).toEqual({ columnKey: "list-venture", taskId: "", field: "column" });
    expect(matches[1]).toEqual({ columnKey: "list-venture", taskId: "t1", field: "task" });
    expect(matches[2]).toEqual({ columnKey: "list-venture", taskId: "t2", field: "body" });
    expect(matches[3]).toEqual({ columnKey: "list-life", taskId: "t3", field: "body" });
  });

  it("只勾选部分范围时只返回该范围，并保留同层原顺序", () => {
    const matches = buildBoardSearchMatches("创业", { column: true, task: false, body: true }, columns);
    expect(matches.map((match) => match.field)).toEqual(["column", "body", "body"]);
    expect(matches.map((match) => match.columnKey)).toEqual(["list-venture", "list-venture", "list-life"]);
  });

  it("不同任务按标题或正文命中时分别计入对应层", () => {
    const matches = buildBoardSearchMatches("创业", { column: false, task: true, body: true }, columns);
    expect(matches.filter((match) => match.taskId === "t1").map((match) => match.field)).toEqual(["task"]);
    expect(matches.filter((match) => match.taskId === "t2").map((match) => match.field)).toEqual(["body"]);
  });

  it("同一任务标题和正文同时命中时分别计入两层", () => {
    const both = [{ key: "c", label: "列", tasks: [{ id: "t", title: "创业标题", notes: "创业正文" }] }];
    const matches = buildBoardSearchMatches("创业", { column: false, task: true, body: true }, both);
    expect(matches).toEqual([
      { columnKey: "c", taskId: "t", field: "task" },
      { columnKey: "c", taskId: "t", field: "body" },
    ]);
  });

  it("正文匹配前去除了子任务标记行", () => {
    const withMark = [{ key: "c", label: "列", tasks: [{ id: "t", title: "任务", notes: "正文\n[[tf:needle]]" }] }];
    expect(buildBoardSearchMatches("needle", all, withMark)).toEqual([]);
    expect(buildBoardSearchMatches("正文", all, withMark)).toEqual([{ columnKey: "c", taskId: "t", field: "body" }]);
  });

  it("查询词大小写不敏感并去掉首尾空白", () => {
    const mixed = [{ key: "c", label: "Alpha", tasks: [{ id: "t", title: "ALPHA task", notes: "alpha body" }] }];
    const matches = buildBoardSearchMatches("  alpha ", all, mixed);
    expect(matches.map((match) => match.field)).toEqual(BOARD_SEARCH_SCOPES);
  });

  it("高亮片段保留原文本并标出全部命中", () => {
    expect(splitHighlight("创业和创业", "创业")).toEqual([
      { text: "创业", hit: true },
      { text: "和", hit: false },
      { text: "创业", hit: true },
    ]);
    expect(splitHighlight("abc", "zzz")).toEqual([{ text: "abc", hit: false }]);
    expect(splitHighlight("abc", "")).toEqual([{ text: "abc", hit: false }]);
    expect(splitHighlight("", "a")).toEqual([]);
  });
});
