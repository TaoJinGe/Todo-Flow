<script setup lang="ts">
// 看板视图：列由后端 Groups 接口返回，拖拽写库。
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useTasksStore } from "../../stores/tasks";
import { useSettingsStore } from "../../stores/settings";
import { useListsStore } from "../../stores/lists";
import { useUiStore } from "../../stores/ui";
import { errorText } from "../../stores/settings";
import type { TaskQuery } from "../../types";
import { listInput, taskInput, taskQuery } from "../../utils/inputs";
import { addDays, todayString } from "../../utils/date";
import { useTaskDrag } from "../../composables/useTaskDrag";
import BoardColumn from "./BoardColumn.vue";
import BoardColumnMenu from "./BoardColumnMenu.vue";
import BoardSearch from "./BoardSearch.vue";
import {
  buildBoardSearchMatches,
  emptyBoardSearchScopes,
  hasBoardSearchScope,
  type BoardSearchScope,
  type BoardSearchScopes,
} from "../../utils/boardSearch";
import { boardColumnLabel } from "../../utils/boardColumnLabel";
import { bumpUsage, listUsage } from "../../composables/useListUsage";
import EmptyState from "../common/EmptyState.vue";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{
  view: string;
  listId: string;
  showCompleted: boolean;
  groupBy: string;
  sortBy: string;
}>();

const tasks = useTasksStore();
const settings = useSettingsStore();
const lists = useListsStore();
const ui = useUiStore();
const drag = useTaskDrag();
const { t } = useI18n();

const dragTaskId = ref("");
const columnDragKey = ref("");
const hideEmpty = ref(false);
const collapsed = ref<Record<string, boolean>>({});
const groupDraft = ref("");
const groupAdding = ref(false);
const groupInput = ref<HTMLInputElement | null>(null);
const baseListID = computed(() => props.listId || (props.view === "inbox" ? "inbox" : ""));
const hasSectionList = computed(() => Boolean(baseListID.value));
let pointerDrag: { id: string; x: number; y: number; active: boolean } | null = null;
let suppressClick = false;

function onPointerDown(event: PointerEvent) {
  // 空白区域按下：进入"抓取画布"平移模式（不触发卡片/列的点击）
  if (isBlankBoardArea(event.target)) {
    beginBoardPan(event);
    return;
  }
  if (event.button !== 0) return;
  const card = (event.target as HTMLElement | null)?.closest<HTMLElement>(".card");
  if (!card?.dataset.taskId) return;
  pointerDrag = { id: card.dataset.taskId, x: event.clientX, y: event.clientY, active: false };
  window.addEventListener("pointermove", onPointerMove);
  window.addEventListener("pointerup", onPointerUp);
}

function onPointerMove(event: PointerEvent) {
  if (!pointerDrag) return;
  if (!pointerDrag.active) {
    if (Math.hypot(event.clientX - pointerDrag.x, event.clientY - pointerDrag.y) < 6) return;
    pointerDrag.active = true;
    dragTaskId.value = pointerDrag.id;
  }
  event.preventDefault();
}

function onPointerUp(event: PointerEvent) {
  const state = pointerDrag;
  pointerDrag = null;
  window.removeEventListener("pointermove", onPointerMove);
  window.removeEventListener("pointerup", onPointerUp);
  if (!state?.active) return;
  suppressClick = true;
  window.setTimeout(() => {
    suppressClick = false;
  }, 0);
  const target = (document.elementFromPoint(event.clientX, event.clientY) as HTMLElement | null)?.closest<HTMLElement>(".column");
  const key = target?.dataset.columnKey;
  if (key) void dropTo(key);
}

function onClickCapture(event: MouseEvent) {
  if (!suppressClick) return;
  event.preventDefault();
  event.stopPropagation();
}

async function beginGroup() {
  groupAdding.value = true;
  await nextTick();
  groupInput.value?.focus();
}

async function submitGroup() {
  const name = groupDraft.value.trim();
  groupAdding.value = false;
  groupDraft.value = "";
  if (!name) return;
  if (props.groupBy === "list") {
    // 首页按清单分列时，新增一列 = 新建一个清单
    await lists.create(listInput({ name, kind: "list", viewMode: "board" }));
  } else {
    await tasks.createSection(baseListID.value, name);
  }
  await reload();
}

// 只有按清单/按分组排列时才能新增列
const canAddGroup = computed(() => props.groupBy === "list" || (props.groupBy === "section" && hasSectionList.value));

async function renameSection(id: string, name: string) {
  // 按清单分组时列标题就是清单名，改的是清单；按分组时改的是分组（section）。
  if (props.groupBy === "list") {
    await lists.update(listInput({ id, name }));
  } else {
    await tasks.renameSection(id, name);
  }
  await reload();
}

async function clearSection(id: string) {
  const list = lists.byId(id);
  const count = list?.count ?? 0;
  const ok = await ui.askConfirm({
    title: t("board.clearList"),
    message: t("board.clearListConfirm", { name: list?.name ?? "", count }),
    danger: true,
  });
  if (!ok) return;
  try {
    await lists.clearTasks(id);
    await reload();
  } catch (error) {
    ui.toast(errorText(error), "error");
  }
}

async function removeSection(id: string) {
  // 按清单分组时删的是整个清单（含任务，进回收站）；按分组时只删分组。
  if (props.groupBy === "list") {
    const list = lists.byId(id);
    const count = list?.count ?? 0;
    // 收集箱是内置清单、数据上不能真删：改为「清空任务 + 从看板隐藏这一列」
    if (id === "inbox") {
      const ok = await ui.askConfirm({
        title: t("board.deleteList"),
        message: t("board.deleteInboxConfirm", { count }),
        danger: true,
      });
      if (!ok) return;
      try {
        if (count > 0) await lists.clearTasks(id);
        await reload();
      } catch (error) {
        ui.toast(errorText(error), "error");
      }
      return;
    }
    const ok = await ui.askConfirm({
      title: t("board.deleteList"),
      message: t("board.deleteListConfirm", { name: list?.name ?? "", count }),
      danger: true,
    });
    if (!ok) return;
    try {
      await lists.removeWithTasks(id);
      await reload();
    } catch (error) {
      ui.toast(errorText(error), "error");
    }
    return;
  }
  const ok = await ui.askConfirm({ title: t("common.delete"), message: t("board.deleteSectionConfirm"), danger: true });
  if (!ok) return;
  await tasks.removeSection(id);
  await reload();
}

function toggleCollapse(key: string) {
  collapsed.value = { ...collapsed.value, [key]: !collapsed.value[key] };
}

const query = computed<TaskQuery>(() =>
  taskQuery({
    view: props.view,
    listId: props.listId || (props.view === "inbox" ? "inbox" : ""),
    // 看板始终取回已完成任务，由每列收进底部折叠区（不在待办里混排）
    includeCompleted: true,
    // 子任务一并取出，用于在父卡片下方预览（未完成的前几条）
    includeSubtasks: true,
    completedOnly: props.view === "completed",
    sortBy: props.sortBy,
    groupBy: props.groupBy,
    limit: 2000,
  }),
);

async function reload() {
  await tasks.load(query.value, "groups");
}

// Shift + 滚轮 = 横向滚动：向下滚内容往左走（看更右边），向上滚往右走。
// 单独注册以拿到 passive:false，才能阻止页面纵向滚动。
function onScrollerWheel(event: WheelEvent) {
  if (!event.shiftKey) return;
  const el = scroller.value;
  if (!el) return;
  event.preventDefault();
  // 滚动条按需显现（停止 1 秒后淡出）
  barVisible.value = true;
  if (shiftTimer) clearTimeout(shiftTimer);
  shiftTimer = setTimeout(() => {
    if (!panning.value) barVisible.value = false;
  }, 1000);
  // 倍率来自设置：1 = 系统默认速度，默认 2 更快一点
  const delta = Math.abs(event.deltaY) >= Math.abs(event.deltaX) ? event.deltaY : event.deltaX;
  el.scrollLeft += delta * settings.wheelSpeed;
}

onMounted(() => {
  document.addEventListener("pointerdown", onDocPointerDown, true);
  scroller.value?.addEventListener("wheel", onScrollerWheel, { passive: false });
  // 任何一列开始滚动或开始交互时，其余列一律复位到顶部
  scroller.value?.addEventListener("scroll", onAnyColumnScroll, true);
  scroller.value?.addEventListener("pointerdown", onColumnPointerDownCapture, true);
});
onBeforeUnmount(() => {
  cancelPendingSearch();
  document.removeEventListener("pointerdown", onDocPointerDown, true);
  scroller.value?.removeEventListener("wheel", onScrollerWheel);
  scroller.value?.removeEventListener("scroll", onAnyColumnScroll, true);
  scroller.value?.removeEventListener("pointerdown", onColumnPointerDownCapture, true);
});

onMounted(reload);
watch(query, reload, { deep: true });

function startDrag(taskId: string) {
  dragTaskId.value = taskId;
  const task = tasks.visibleTasks.find((item) => item.id === taskId);
  drag.start({ id: taskId, parentId: task?.parentId ?? "", title: task?.title ?? "" });
}

// 拖到另一张卡片上：变成那张卡片的子任务（同时对齐到它的清单）
function endDrag() {
  dragTaskId.value = "";
  drag.end();
}

async function dropOnCard(targetId: string) {
  const item = drag.dragging.value;
  drag.end();
  const id = dragTaskId.value || item?.id || "";
  dragTaskId.value = "";
  if (!id || id === targetId) return;
  const target = tasks.visibleTasks.find((entry) => entry.id === targetId);
  await tasks.patch(id, {
    parentId: targetId,
    listId: target?.listId ?? undefined,
  });
  await reload();
}

async function dropTo(columnKey: string) {
  // 卡片拖拽走 dragTaskId，子任务行拖拽只写了共享 state，这里统一取值
  const dragged = drag.dragging.value;
  const id = dragTaskId.value || dragged?.id || "";
  dragTaskId.value = "";
  // 从子任务拖到列上 = 从父任务里拿出来，重新成为独立待办
  const detach = Boolean(dragged && dragged.id === id && dragged.parentId);
  drag.end();
  if (!id) return;
  await applyColumnDrop(columnKey, id);
  if (detach) await tasks.patch(id, { parentId: "" });
}

async function applyColumnDrop(columnKey: string, id: string) {
  if (props.groupBy === "list") {
    await tasks.move(id, columnKey);
    return;
  }
  if (props.groupBy === "due") {
    const today = todayString();
    const map: Record<string, string> = {
      overdue: addDays(today, -1),
      today,
      tomorrow: addDays(today, 1),
      next7: addDays(today, 3),
      later: addDays(today, 14),
      none: "",
    };
    await tasks.patch(id, { dueDate: map[columnKey] ?? "" });
    return;
  }
  if (props.groupBy === "priority") {
    await tasks.patch(id, { priority: Number(columnKey) });
    return;
  }
  if (props.groupBy === "section") {
    await tasks.patch(id, { sectionId: columnKey === "ungrouped" ? "" : columnKey });
    return;
  }
}

async function addTo(columnKey: string, title: string) {
  if (!title.trim()) return;
  bumpUsage(columnKey);
  let listId = props.listId;
  if (props.groupBy === "list") listId = columnKey;
  if (!listId) listId = lists.inbox?.id ?? "inbox";
  const sectionId = props.groupBy === "section" && columnKey !== "ungrouped" ? columnKey : null;
  const created = await tasks.create(
    taskInput({
      title: title.trim(),
      listId,
      priority: props.groupBy === "priority" ? Number(columnKey) : null,
      sectionId,
    }),
  );
  ui.toast(t("toast.taskCreated"), "success");
}

// 高频优先的计数：新建、勾选、修改、删除才算"用了这一列"；只是点开看看不计入
function toggleTask(listKey: string, taskId: string) {
  bumpUsage(listKey);
  void toggle(taskId);
}

function selectTask(_listKey: string, taskId: string) {
  tasks.select(taskId);
}

async function toggle(taskId: string) {
  const task = tasks.visibleTasks.find((item) => item.id === taskId);
  if (task) await tasks.toggleDone(task);
}

// 看板列：只展示顶层任务，子任务收进 children 供父卡片下方预览（只给未完成的，最多 3 条）
const columns = computed(() =>
  tasks.groups.map((column) => {
    const all = column.tasks ?? [];
    const children: Record<string, typeof all> = {};
    for (const item of all) {
      if (!item.parentId || item.status === "done") continue;
      if (!children[item.parentId]) children[item.parentId] = [];
      children[item.parentId].push(item);
    }
    return { ...column, tasks: all.filter((item) => !item.parentId), children };
  }),
);

/* ---------- 高频优先：按各列使用次数自动排序 ---------- */
// 计数只在"新建/勾选/修改/删除任务"时加，纯浏览（打开详情）不计数
function columnsByUsage(list: typeof columns.value): typeof columns.value {
  const usage = listUsage.value;
  return list.slice().sort((a, b) => (usage[b.key] ?? 0) - (usage[a.key] ?? 0));
}
const visibleColumns = computed(() => {
  const filtered = columns.value
    // 收集箱是系统内置清单：里面没任务时不出现在看板上，避免每次启动都冒出一个 "Inbox 0"
    .filter((column) => !(column.key === "inbox" && (column.tasks ?? []).length === 0))
    .filter((column) => !hideEmpty.value || (column.tasks ?? []).length > 0);
  // 高频优先：用的最多的列排最左，次数相同时保持手动顺序
  const base = settings.autoSortByUsage ? columnsByUsage(filtered) : filtered;
  const order = previewOrder.value;
  if (!order.length) return base;
  // 拖拽中按预览顺序渲染：被拖的列让出空位，其它列实时实时挤开
  const byKey = new Map(base.map((column) => [column.key, column]));
  const sorted = order.map((key) => byKey.get(key)).filter((column): column is (typeof base)[number] => Boolean(column));
  for (const column of base) {
    if (!order.includes(column.key)) sorted.push(column);
  }
  return sorted;
});

/* ---------- 顶部搜索：多选范围、实时定位与高亮 ---------- */

const searchQuery = ref("");
const searchIndex = ref(0);
const searchScopes = ref<BoardSearchScopes>(emptyBoardSearchScopes());
const searchColumns = computed(() =>
  visibleColumns.value.map((column) => ({
    key: column.key,
    label: boardColumnLabel(column.label, (key) => t(key)),
    tasks: column.tasks ?? [],
  })),
);
const searchMatches = computed(() =>
  buildBoardSearchMatches(searchQuery.value, searchScopes.value, searchColumns.value),
);
const searchHasScope = computed(() => hasBoardSearchScope(searchScopes.value));
const SEARCH_DEBOUNCE_MS = 600;
const searchComposing = ref(false);
let searchTimer: ReturnType<typeof setTimeout> | null = null;

function toggleSearchScope(scope: BoardSearchScope) {
  searchScopes.value = { ...searchScopes.value, [scope]: !searchScopes.value[scope] };
}

function cancelPendingSearch() {
  if (searchTimer !== null) {
    clearTimeout(searchTimer);
    searchTimer = null;
  }
}

// 输入停顿/输入法完成后的统一入口：重置索引并从第一条定位。
function runSearchNow() {
  cancelPendingSearch();
  searchIndex.value = 0;
  lastColumnEl = null;
  if (!searchQuery.value.trim() || !searchHasScope.value) {
    clearHighlight();
    return;
  }
  void applySearchMatch();
}

// 输入中不立即滚动：等输入法组合结束且停止输入 600ms 后才定位。
function scheduleSearch() {
  cancelPendingSearch();
  searchIndex.value = 0;
  lastColumnEl = null;
  clearHighlight();
  if (searchComposing.value) return;
  if (!searchQuery.value.trim() || !searchHasScope.value) return;
  searchTimer = setTimeout(() => {
    searchTimer = null;
    runSearchNow();
  }, SEARCH_DEBOUNCE_MS);
}

function onSearchCompositionStart() {
  searchComposing.value = true;
  cancelPendingSearch();
}

function onSearchCompositionEnd() {
  searchComposing.value = false;
  scheduleSearch();
}

// 搜索高亮：只在命中的文字上加浅黄底（不再给整张卡片描边）
const markActive = ref(false);
// 上一次定位到的列，切下一条时把上一条的列滚回顶部
let lastColumnEl: HTMLElement | null = null;
function columnOf(el: HTMLElement): HTMLElement | null {
  return el.closest<HTMLElement>(".column");
}

// 点搜索区域以外任何位置：清空关键字、取消全部筛选并取消高亮。
function onDocPointerDown(event: PointerEvent) {
  const target = event.target as HTMLElement | null;
  if (target?.closest?.(".board-search")) return;
  if (searchQuery.value || searchHasScope.value || markActive.value) {
    clearSearch();
    (document.activeElement as HTMLElement | null)?.blur?.();
  }
}

function clearHighlight() {
  markActive.value = false;
}

const searchTerm = computed(() => (markActive.value ? searchQuery.value.trim() : ""));
const activeMatch = computed(() => (markActive.value ? searchMatches.value[searchIndex.value] : undefined));
// 只标注当前定位到的那一条任务/列，其它命中项等按到它时才高亮
const searchTaskId = computed(() => {
  return activeMatch.value && activeMatch.value.field !== "column" ? activeMatch.value.taskId : "";
});
const searchColumnKey = computed(() =>
  activeMatch.value?.field === "column" ? activeMatch.value.columnKey : "",
);
function markHighlight() {
  markActive.value = true;
}

// 把除 keep 之外的列都滚回顶部：任何时刻只允许一列停在滚动位置
function resetOtherColumnScroll(keep: HTMLElement | null) {
  const root = scroller.value;
  if (!root) return;
  for (const body of Array.from(root.querySelectorAll<HTMLElement>(".col-body"))) {
    if (keep && keep.contains(body)) continue;
    if (body.scrollTop !== 0) body.scrollTop = 0;
  }
}

// 在某一列里按下（编辑、加任务、勾选等）：其余列一律复位到顶部
function onColumnPointerDownCapture(event: Event) {
  const target = event.target as HTMLElement | null;
  const column = target?.closest?.(".column") ?? null;
  resetOtherColumnScroll(column as HTMLElement | null);
}

// 列内滚动（scroll 不冒泡，用捕获阶段监听）：另一列开始滚时，上一列复位到顶部
function onAnyColumnScroll(event: Event) {
  const body = event.target as HTMLElement | null;
  if (!body?.classList?.contains("col-body")) return;
  if (body.scrollTop <= 0) return;
  resetOtherColumnScroll(body.closest<HTMLElement>(".column"));
}

async function applySearchMatch() {
  const match = searchMatches.value[searchIndex.value];
  if (!match) {
    clearHighlight();
    return;
  }
  await nextTick();
  // 上一条的列（哪怕同列）先复位到顶部，再定位到新的一条
  if (lastColumnEl) {
    const body = lastColumnEl.querySelector<HTMLElement>(".col-body");
    if (body) body.scrollTop = 0;
  }
  if (match.field === "column") {
    const column = Array.from(scroller.value?.querySelectorAll<HTMLElement>(".column") ?? []).find(
      (el) => el.dataset.columnKey === match.columnKey,
    );
    if (!column) return;
    lastColumnEl = column;
    markHighlight();
    column.scrollIntoView({ block: "nearest", inline: "center", behavior: "smooth" });
    return;
  }
  const el = document.querySelector<HTMLElement>(`[data-task-id="${match.taskId}"]`);
  if (!el) return;
  lastColumnEl = columnOf(el);
  markHighlight();
  // 横向滚到那一列、纵向滚到那张卡片
  el.scrollIntoView({ block: "center", inline: "center", behavior: "smooth" });
}

function onSearchInput(value: string) {
  searchQuery.value = value;
}

// Enter 不再是搜索的前提；仍然可用于重新从第一条开始。
function submitSearch() {
  if (!searchQuery.value.trim()) {
    clearSearch();
    return;
  }
  runSearchNow();
}

// 回到第一条结果
function goFirstSearch() {
  if (!searchMatches.value.length) return;
  cancelPendingSearch();
  searchIndex.value = 0;
  void applySearchMatch();
}

function stepSearch(delta: number) {
  const total = searchMatches.value.length;
  if (!total) return;
  cancelPendingSearch();
  searchIndex.value = (searchIndex.value + delta + total) % total;
  void applySearchMatch();
}

function clearSearch() {
  cancelPendingSearch();
  searchComposing.value = false;
  searchQuery.value = "";
  searchScopes.value = emptyBoardSearchScopes();
  searchIndex.value = 0;
  clearHighlight();
  lastColumnEl = null;
}

// 输入/范围变化先清掉旧高亮，等输入法组合结束且停止输入 600ms 后再定位。
watch(
  [searchQuery, () => searchScopes.value.column, () => searchScopes.value.task, () => searchScopes.value.body],
  () => scheduleSearch(),
);
/* ---------- 列拖拽（指针实现：整列浮起跟手，其余列实时让位） ---------- */

// 列菜单：全局只有一个，Teleport 到 body 并按视口夹取位置
const colMenu = ref<{ key: string; x: number; y: number } | null>(null);
const renamingKey = ref("");

// 重命名输入框：点其它任何地方都要退出编辑（不能只依赖 blur，
// 因为点击看板空白会 preventDefault 阻止焦点转移）
function onDocPointerDownWhileRenaming(event: PointerEvent) {
  if (!renamingKey.value) return;
  const target = event.target as HTMLElement | null;
  if (target?.closest(".rename-input")) return;
  const input = document.querySelector<HTMLInputElement>(`.rename-input[data-rename="${renamingKey.value}"]`);
  input?.blur();
  renamingKey.value = "";
}

watch(
  () => Boolean(renamingKey.value),
  (active) => {
    if (active) document.addEventListener("pointerdown", onDocPointerDownWhileRenaming, true);
    else document.removeEventListener("pointerdown", onDocPointerDownWhileRenaming, true);
  },
);

onBeforeUnmount(() => {
  document.removeEventListener("pointerdown", onDocPointerDownWhileRenaming, true);
});


function openColumnMenu(key: string, event: MouseEvent) {
  const rect = (event.currentTarget as HTMLElement | null)?.getBoundingClientRect();
  const x = event.clientX || (rect ? rect.left : 0);
  const y = event.clientY || (rect ? rect.bottom + 4 : 0);
  colMenu.value = { key, x, y };
}

function menuColumn() {
  const key = colMenu.value?.key ?? "";
  return visibleColumns.value.find((column) => column.key === key);
}

function menuAction(action: "edit" | "clear" | "remove") {
  const key = colMenu.value?.key ?? "";
  colMenu.value = null;
  if (!key) return;
  if (action === "edit") renamingKey.value = key;
  else if (action === "clear") void clearSection(key);
  else void removeSection(key);
}

/* ---------- 底部横向滚动条：按需显示 + 空白处按住拖动平移 ---------- */

const scroller = ref<HTMLElement | null>(null);
const barVisible = ref(false);
const panning = ref(false);
let shiftTimer: ReturnType<typeof setTimeout> | null = null;
let panStart = { x: 0, left: 0, active: false };

// 后端在隐藏前发 app:before-hide（ui.boardResetNonce +1）；这里立即把看板复位到初始视图
// （最左、各列顶部，并退出搜索）。等这次复位绘制完成后，前端才回传 hide-ready 让窗口隐藏，
// 这样重新显示时的最后一帧/第一帧都已是复位后的状态，不会闪旧画面。
function resetBoardViewBeforeHide() {
  const root = scroller.value;
  if (root) {
    root.scrollLeft = 0;
    root.scrollTop = 0;
    for (const body of Array.from(root.querySelectorAll<HTMLElement>(".col-body"))) {
      body.scrollTop = 0;
    }
  }
  clearSearch();
}

watch(
  () => ui.boardResetNonce,
  () => {
    if (settings.resetBoardOnShow) resetBoardViewBeforeHide();
  },
  { flush: "sync" },
);

// 鼠标靠近看板底部 / 正在拖动 / Shift+滚轮时，把横向滚动条亮出来
function onBoardPointerMove(event: PointerEvent) {
  const el = scroller.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const nearBottom = event.clientY > rect.bottom - 56;
  if (nearBottom && !barVisible.value) barVisible.value = true;
  else if (!nearBottom && !panning.value && barVisible.value) barVisible.value = false;
}

function onBoardPointerLeave() {
  if (!panning.value) barVisible.value = false;
}


// 空白处（列与列之间的缝隙、列外层空白）按住就能左右拖动看板
function isBlankBoardArea(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el || !el.closest) return false;
  // 任何交互元素都不算空白：输入框、按钮、"添加分组"等，否则 preventDefault 会让它们无法聚焦
  if (el.closest("input, textarea, select, button, a, .add-column, .board-search, .col-menu")) return false;
  if (!el.closest(".column")) return true;
  // 列内部：只认列体的空白处，卡片、标题、按钮等交互元素仍然正常点击
  const body = el.closest(".col-body");
  if (!body) return false;
  return !el.closest(".card, .add-block, .quick-add, input, button, .doc-row");
}

function beginBoardPan(event: PointerEvent) {
  if (event.button !== 0) return;
  const el = scroller.value;
  if (!el) return;
  // 阻止拖动时进入文字选择模式（贴边继续拖不会把标题刷蓝）
  event.preventDefault();
  document.getSelection()?.removeAllRanges();
  document.body.classList.add("tf-panning");
  document.body.style.userSelect = "none";
  panStart = { x: event.clientX, left: el.scrollLeft, active: true };
  panning.value = true;
  barVisible.value = true;
  document.body.style.cursor = "grabbing";
  window.addEventListener("pointermove", moveBoardPan);
  window.addEventListener("pointerup", endBoardPan, { once: true });
}

function moveBoardPan(event: PointerEvent) {
  const el = scroller.value;
  if (!el || !panStart.active) return;
  // 手指往左拖 → 内容跟着往左走（scrollLeft 变大），和按住画布拖动一致
  el.scrollLeft = panStart.left - (event.clientX - panStart.x);
}

function endBoardPan() {
  panStart.active = false;
  panning.value = false;
  document.body.classList.remove("tf-panning");
  document.body.style.userSelect = "";
  document.body.style.cursor = "";
  window.removeEventListener("pointermove", moveBoardPan);
  if (!barVisible.value) barVisible.value = false;
}

onBeforeUnmount(() => {
  window.removeEventListener("pointermove", moveBoardPan);
  if (shiftTimer) clearTimeout(shiftTimer);
});

const previewOrder = ref<string[]>([]);
const floating = ref<{ key: string; left: number; top: number; width: number; height: number } | null>(null);
let dragOffset = { x: 0, y: 0 };
let autoScrollRaf = 0;
let autoScrollDir = 0;
let autoScrollSpeed = 0;
let lastPointerX: number | null = null;

function columnElements(): HTMLElement[] {
  return Array.from(document.querySelectorAll<HTMLElement>(".scroller .column"));
}

// 列头按下：先只记录，移动超过阈值才开始拖动；
// 没移动就松手 = 点标题，进入重命名（和以前直接点标题一样）。
let pendingColumn: { key: string; x: number; y: number; el: HTMLElement } | null = null;
function beginColumnDrag(key: string, event: PointerEvent) {
  if (props.groupBy !== "list" && props.groupBy !== "section") return;
  const el = (event.currentTarget as HTMLElement).closest<HTMLElement>(".column");
  if (!el) return;
  pendingColumn = { key, x: event.clientX, y: event.clientY, el };
  window.addEventListener("pointermove", onPendingColumnMove);
  window.addEventListener("pointerup", onPendingColumnUp, { once: true });
}
function onPendingColumnMove(event: PointerEvent) {
  if (!pendingColumn) return;
  const dx = event.clientX - pendingColumn.x;
  const dy = event.clientY - pendingColumn.y;
  if (Math.hypot(dx, dy) < 5) return;
  const { key, el, x, y } = pendingColumn;
  cancelPendingColumn();
  startColumnDrag(key, el, x, y);
  moveColumnDrag(event);
}
function onPendingColumnUp() {
  const pending = pendingColumn;
  cancelPendingColumn();
  // 没拖动 = 单击标题，直接进入重命名
  if (pending) renamingKey.value = pending.key;
}
function cancelPendingColumn() {
  pendingColumn = null;
  window.removeEventListener("pointermove", onPendingColumnMove);
  window.removeEventListener("pointerup", onPendingColumnUp);
}
function startColumnDrag(key: string, el: HTMLElement, startX: number, startY: number) {
  const rect = el.getBoundingClientRect();
  dragOffset = { x: startX - rect.left, y: startY - rect.top };
  columnDragKey.value = key;
  previewOrder.value = visibleColumns.value.map((column) => column.key);
  floating.value = { key, left: rect.left, top: rect.top, width: rect.width, height: rect.height };
  lastPointerX = startX;
  window.addEventListener("pointermove", moveColumnDrag);
  window.addEventListener("pointerup", endColumnDrag, { once: true });
  document.body.style.cursor = "grabbing";
}
// 拖到看板左右边缘时自动横向滚动，让远处的列也能拖到最前/最后
function updateAutoScroll(clientX: number) {
  const el = scroller.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  const EDGE = 80;
  const MAX = 14;
  const MIN = 2;
  let dir = 0;
  let speed = 0;
  if (clientX < rect.left + EDGE) {
    dir = -1;
    speed = MIN + (MAX - MIN) * Math.min(1, (rect.left + EDGE - clientX) / EDGE);
  } else if (clientX > rect.right - EDGE) {
    dir = 1;
    speed = MIN + (MAX - MIN) * Math.min(1, (clientX - (rect.right - EDGE)) / EDGE);
  }
  autoScrollDir = dir;
  autoScrollSpeed = speed;
  if (dir !== 0) startAutoScroll();
  else stopAutoScroll();
}

function startAutoScroll() {
  if (autoScrollRaf) return;
  const step = () => {
    const el = scroller.value;
    if (!el || autoScrollDir === 0) {
      autoScrollRaf = 0;
      return;
    }
    const before = el.scrollLeft;
    el.scrollLeft = before + autoScrollDir * autoScrollSpeed;
    if (el.scrollLeft !== before && lastPointerX !== null) {
      // 滚动后列位置变了，落点要按新的位置重算
      updateDropPreview(lastPointerX);
    }
    autoScrollRaf = requestAnimationFrame(step);
  };
  autoScrollRaf = requestAnimationFrame(step);
}

function stopAutoScroll() {
  autoScrollDir = 0;
  if (autoScrollRaf) {
    cancelAnimationFrame(autoScrollRaf);
    autoScrollRaf = 0;
  }
}

function moveColumnDrag(event: PointerEvent) {
  lastPointerX = event.clientX;
  updateAutoScroll(event.clientX);
  updateDropPreview(event.clientX);
}

function updateDropPreview(clientX: number) {
  if (!floating.value) return;
  floating.value = {
    ...floating.value,
    left: clientX - dragOffset.x,
    top: floating.value.top,
  };
  const others = columnElements().filter((el) => el.dataset.columnKey !== columnDragKey.value);
  let index = others.length;
  for (let i = 0; i < others.length; i += 1) {
    const rect = others[i].getBoundingClientRect();
    if (clientX < rect.left + rect.width / 2) { index = i; break; }
  }
  const order = others.map((el) => el.dataset.columnKey ?? "").filter(Boolean);
  order.splice(index, 0, columnDragKey.value);
  const withHidden = [...order, ...previewOrder.value.filter((key) => !order.includes(key))];
  if (withHidden.join() !== previewOrder.value.join()) previewOrder.value = withHidden;
}

async function endColumnDrag() {
  stopAutoScroll();
  lastPointerX = null;
  window.removeEventListener("pointermove", moveColumnDrag);
  document.body.style.cursor = "";
  const key = columnDragKey.value;
  const order = previewOrder.value.slice();
  columnDragKey.value = "";
  previewOrder.value = [];
  floating.value = null;
  if (!key || order.length === 0) return;
  if (props.groupBy === "list") {
    await lists.reorder(order);
  } else if (props.groupBy === "section") {
    await tasks.reorderSections(order.filter((item) => item !== "ungrouped"));
  } else {
    return;
  }
  await reload();
}

</script>

<template>
  <Teleport defer to="#board-search-slot">
    <BoardSearch
      :query="searchQuery"
      :count="searchMatches.length"
      :index="searchIndex"
      :scopes="searchScopes"
      @update:query="onSearchInput"
      @composition-start="onSearchCompositionStart"
      @composition-end="onSearchCompositionEnd"
      @toggle-scope="toggleSearchScope"
      @prev="stepSearch(-1)"
      @next="stepSearch(1)"
      @first="goFirstSearch"
      @clear="clearSearch"
      @submit="submitSearch"
    />
  </Teleport>
  <div class="board">
    <div
      ref="scroller"
      class="scroller"
      :class="{ 'bar-visible': barVisible, panning }"
      @pointerdown="onPointerDown"
      @pointermove="onBoardPointerMove"
      @pointerleave="onBoardPointerLeave"
      @click.capture="onClickCapture"
    >
      <template v-for="column in visibleColumns" :key="column.key">
        <!-- 拖拽时被拖的列脱流浮起，这里留一个同宽空位让其它列让开 -->
        <div
          v-if="columnDragKey === column.key"
          class="column-slot"
          :style="{ width: `${settings.boardColumnWidth}px` }"
        />
        <BoardColumn
          :column="column"
          :width="settings.boardColumnWidth"
          :show-completed="showCompleted"
          :show-count="settings.showTaskCounts"
          :draggable-column="groupBy === 'list' || groupBy === 'section'"
          :section-mode="groupBy === 'section'"
          :list-mode="groupBy === 'list'"
          :children="column.children"
          :collapsed="Boolean(collapsed[column.key])"
          :floating="floating && floating.key === column.key ? floating : null"
          @column-pointer-drag="beginColumnDrag(column.key, $event)"
          @drag-start="startDrag"
          @drag-end="endDrag"
          @drop-task="dropTo(column.key)"
          @drop-on-card="dropOnCard"
          @toggle-collapse="toggleCollapse"
          @rename-section="renameSection"
          @remove-section="removeSection"
          @clear-section="clearSection"
          @request-menu="openColumnMenu"
          :renaming-column="renamingKey === column.key"
          :search-term="searchTerm"
          :search-task-id="searchTaskId"
          :search-column-key="searchColumnKey"
          @rename-done="renamingKey = ''"
          @add-task="(title) => addTo(column.key, title)"
          @toggle="toggleTask(column.key, $event)"
          @select="selectTask(column.key, $event)"
        />
      </template>
      <!-- 跟在最后一列后面：按清单分组时新建一列清单，按分组时新建一个分组 -->
      <BoardColumnMenu
        v-if="colMenu"
        :x="colMenu.x"
        :y="colMenu.y"
        :list-mode="groupBy === 'list'"
        :is-inbox="colMenu.key === 'inbox'"
        @edit="menuAction('edit')"
        @clear="menuAction('clear')"
        @remove="menuAction('remove')"
        @close="colMenu = null"
      />
      <div v-if="canAddGroup" class="add-column" :style="{ width: `${settings.boardColumnWidth}px` }">
        <input
          v-if="groupAdding"
          ref="groupInput"
          v-model="groupDraft"
          type="text"
          class="group-input"
          :placeholder="t('board.addGroup')"
          @keydown.enter.prevent="submitGroup"
          @keydown.esc="groupAdding = false"
          @blur="submitGroup"
        />
        <button v-else type="button" class="add-column-btn" @click="beginGroup">
          <AppIcon name="plus" :size="15" />
          <span>{{ t("board.addGroup") }}</span>
        </button>
      </div>
      <div v-if="visibleColumns.length === 0" class="board-empty">
        <EmptyState :title="t('task.noTasks')" :hint="t('task.noTasksHint')" />
      </div>
    </div>
  </div>
</template>

<style scoped src="../../styles/board-view.css"></style>
