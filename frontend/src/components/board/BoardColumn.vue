<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import type { TaskGroup } from "../../types";
import TaskCard from "../task/TaskCard.vue";
import AppIcon from "../common/AppIcon.vue";
import { boardColumnLabel } from "../../utils/boardColumnLabel";
import { splitHighlight } from "../../utils/boardSearch";

const props = withDefaults(
  defineProps<{
    column: TaskGroup;
    width: number;
    showCount: boolean;
    showCompleted?: boolean;
    draggableColumn?: boolean;
    collapsed?: boolean;
    sectionMode?: boolean;
    listMode?: boolean;
    floating?: { left: number; top: number; width: number; height: number } | null;
    renamingColumn?: boolean;
    children?: Record<string, import("../../types").Task[]>;
    searchTerm?: string;
    searchTaskId?: string;
    searchColumnKey?: string;
  }>(),
  { showCount: true, showCompleted: false, draggableColumn: false, collapsed: false, sectionMode: false, listMode: false, floating: null, renamingColumn: false, searchTerm: "", searchTaskId: "", searchColumnKey: "" },
);
const emit = defineEmits<{
  dragStart: [taskId: string];
  dragEnd: [];
  dropTask: [];
  addTask: [title: string];
  toggle: [taskId: string];
  select: [taskId: string];
  columnPointerDrag: [event: PointerEvent];
  dropOnCard: [taskId: string];
  toggleCollapse: [key: string];
  renameSection: [id: string, name: string];
  removeSection: [id: string];
  clearSection: [id: string];
  requestMenu: [key: string, event: MouseEvent];
  renameDone: [];
}>();

const { t } = useI18n();
const adding = ref(false);
const draft = ref("");
const inputRef = ref<HTMLTextAreaElement | null>(null);
const dropActive = ref(false);
const renaming = ref(false);
const nameDraft = ref("");

// 只有真实分组（非系统分组）才允许改名
const canRename = computed(() => (props.sectionMode || props.listMode) && props.column.key !== "ungrouped");

// 菜单由看板统一渲染：既不会被列容器裁切，也不会同时冒出多个
function requestMenu(event: MouseEvent) {
  if (!canRename.value) return;
  emit("requestMenu", props.column.key, event);
}

// 父级菜单点「编辑」后，把这一列切进重命名态
watch(
  () => props.renamingColumn,
  async (active) => {
    // 父级收起重命名（点空白/其它列）时同步关掉输入框
    if (!active) {
      renaming.value = false;
      return;
    }
    if (!canRename.value) return;
    renaming.value = true;
    nameDraft.value = props.column.label;
    await nextTick();
    (document.querySelector(`[data-rename="${props.column.key}"]`) as HTMLInputElement | null)?.focus();
  },
);

function submitRename() {
  const name = nameDraft.value.trim();
  renaming.value = false;
  emit("renameDone");
  if (name && name !== props.column.label) emit("renameSection", props.column.key, name);
}

function cancelRename() {
  renaming.value = false;
  emit("renameDone");
}

const label = computed(() => {
  return boardColumnLabel(props.column.label, (key) => t(key));
});

const titleParts = computed(() =>
  props.searchColumnKey === props.column.key
    ? splitHighlight(label.value, props.searchTerm ?? "")
    : [{ text: label.value, hit: false }],
);

const visibleTasks = computed(() => props.column.tasks ?? []);
// 已完成任务不混在待办里，收进分组底部的折叠区；按完成时间倒序，最多展示 20 条
const activeTasks = computed(() => visibleTasks.value.filter((task) => task.status !== "done"));
const allDoneTasks = computed(() =>
  visibleTasks.value
    .filter((task) => task.status === "done")
    .sort((a, b) => String(b.completedAt ?? "").localeCompare(String(a.completedAt ?? ""))),
);
const doneTasks = computed(() => allDoneTasks.value.slice(0, 20));
const doneOpen = ref(false);
// 拖拽时整列脱离文档流浮在指针下，其余列保持原位让出空位
const columnStyle = computed(() => {
  const base = { width: props.collapsed ? "56px" : `${props.width}px` };
  const f = props.floating;
  if (!f) return base;
  return {
    ...base,
    position: "fixed" as const,
    left: `${f.left}px`,
    top: `${f.top}px`,
    width: `${f.width}px`,
    height: `${f.height}px`,
    zIndex: 60,
  };
});const isEmpty = computed(() => visibleTasks.value.length === 0);

// 滚动时短暂显示滚动条：鼠标停在别处也知道这一列在滚
// ---------- 自定义滚动条 ----------
// 用自绘滑块代替原生滚动条：原生滚动条即使滑块透明，点击轨道也会让该列滚动，
// 导致点击列与列之间的缝隙时整列跳位、还抢走了左右拖拽。
const bodyRef = ref<HTMLElement | null>(null);
const scrollTop = ref(0);
const scrollHeight = ref(0);
const clientHeight = ref(0);
const canScroll = computed(() => scrollHeight.value > clientHeight.value + 1);
const dragging = ref(false);

function syncScroll() {
  const el = bodyRef.value;
  if (!el) return;
  scrollTop.value = el.scrollTop;
  scrollHeight.value = el.scrollHeight;
  clientHeight.value = el.clientHeight;
}

const thumbStyle = computed(() => {
  const client = Math.max(clientHeight.value, 1);
  const ratio = Math.min(1, client / Math.max(scrollHeight.value, 1));
  const height = Math.max(24, Math.round(client * ratio));
  const maxTop = Math.max(client - height, 0);
  const maxScroll = Math.max(scrollHeight.value - client, 1);
  const top = Math.round((scrollTop.value / maxScroll) * maxTop);
  return { height: `${height}px`, transform: `translateY(${top}px)` };
});

let dragStartY = 0;
let dragStartTop = 0;

function onThumbMove(event: PointerEvent) {
  const el = bodyRef.value;
  if (!el) return;
  const client = Math.max(clientHeight.value, 1);
  const maxScroll = Math.max(scrollHeight.value - client, 0);
  const ratio = maxScroll / Math.max(client - Math.max(24, client * Math.min(1, client / Math.max(scrollHeight.value, 1))), 1);
  el.scrollTop = dragStartTop + (event.clientY - dragStartY) * ratio;
}

function onThumbUp() {
  dragging.value = false;
  window.removeEventListener("pointermove", onThumbMove);
  window.removeEventListener("pointerup", onThumbUp);
}

function startThumbDrag(event: PointerEvent) {
  if (event.button !== 0) return;
  dragging.value = true;
  dragStartY = event.clientY;
  dragStartTop = bodyRef.value?.scrollTop ?? 0;
  window.addEventListener("pointermove", onThumbMove);
  window.addEventListener("pointerup", onThumbUp);
}

function onBodyScroll(event?: Event) {
  markScrolling(event);
  syncScroll();
}

onMounted(() => {
  syncScroll();
  window.addEventListener("resize", syncScroll);
});

watch(
  () => props.column.tasks,
  () => nextTick().then(syncScroll),
);
const scrolling = ref(false);
let scrollTimer: ReturnType<typeof setTimeout> | null = null;
function markScrolling(event?: Event) {
  // Shift + 滚轮是"横向滚动整个看板"，不是滚这一列：不要点亮列的滚动条
  if (event instanceof WheelEvent && event.shiftKey) return;
  scrolling.value = true;
  if (scrollTimer) clearTimeout(scrollTimer);
  scrollTimer = setTimeout(() => {
    scrolling.value = false;
  }, 500);
}
onBeforeUnmount(() => {
  if (scrollTimer) clearTimeout(scrollTimer);
});

async function beginAdd() {
  adding.value = true;
  await nextTick();
  inputRef.value?.focus();
  autosize();
}

// 输入框随内容自动长高（Shift+Enter 换行后也一样），最多 8 行后内部滚动
function autosize(event?: Event) {
  const el = (event?.target as HTMLTextAreaElement | null) ?? inputRef.value;
  if (!el) return;
  el.style.height = "auto";
  el.style.height = `${Math.min(el.scrollHeight, 160)}px`;
}

function submit() {
  // 去掉纯空行但保留用户自己的换行结构
  const value = draft.value.replace(/\n{3,}/g, "\n\n").trim();
  if (!value) {
    adding.value = false;
    return;
  }
  emit("addTask", value);
  draft.value = "";
  // 提交后清空并恢复单行高度
  void nextTick().then(() => autosize());
}

function onDragOver(event: DragEvent) {
  event.preventDefault();
  dropActive.value = true;
}

function onDrop(event: DragEvent) {
  event.preventDefault();
  dropActive.value = false;
  emit("dropTask");
}

// 列拖拽：按下标题开始，移动与抬起由看板统一处理（整列浮起跟手、其它列实时让位）
function onColumnPointerDown(event: PointerEvent) {
  if (!props.draggableColumn || event.button !== 0) return;
  const target = event.target as HTMLElement;
  if (target.closest("button, input, .col-menu")) return;
  event.preventDefault();
  emit("columnPointerDrag", event);
}

function onDragStart(event: DragEvent, taskId: string) {
  event.dataTransfer?.setData("text/plain", taskId);
  event.dataTransfer!.effectAllowed = "move";
  emit("dragStart", taskId);
}
</script>

<template>
  <section
    class="column"
    :data-column-key="column.key"
    :class="{ 'drop-active': dropActive, collapsed: props.collapsed, empty: isEmpty, floating: Boolean(props.floating) }"
    :style="columnStyle"
    @dragover="onDragOver"
    @dragleave="dropActive = false"
    @drop="onDrop"
  >
    <header
      class="col-head"
      :class="{ draggable: draggableColumn }"
      @pointerdown="onColumnPointerDown"
      @contextmenu.prevent.stop="requestMenu"
      @dragover.prevent
    >
      <input
        v-if="!props.collapsed && renaming"
        :data-rename="column.key"
        v-model="nameDraft"
        type="text"
        class="rename-input"
        @keydown.enter.prevent="submitRename"
        @keydown.esc="cancelRename"
        @blur="submitRename"
      />
      <span
        v-else-if="!props.collapsed"
        class="name"
        :class="{ editable: canRename }"
        :title="canRename ? t('common.edit') : undefined"
      ><template v-for="(part, index) in titleParts" :key="index"><mark v-if="part.hit" class="search-mark">{{ part.text }}</mark><template v-else>{{ part.text }}</template></template></span>
      <span v-if="!props.collapsed && showCount" class="count">{{ activeTasks.length }}</span>
      <div
        v-if="!props.collapsed && (sectionMode || listMode) && column.key !== 'ungrouped'"
        class="col-menu-wrap"
        @click.stop
      >
        <button type="button" class="more" :title="t('common.more')" @click="requestMenu">
          <AppIcon name="more" :size="15" />
        </button>
      </div>
    </header>
    <div v-show="!props.collapsed" class="col-body-wrap">
    <div
      ref="bodyRef"
      class="col-body scroll"
      :class="{ scrolling }"
      @wheel.passive="onBodyScroll"
      @scroll.passive="onBodyScroll"
    >
      <div class="add-block">
        <div v-if="adding" class="quick-add">
          <textarea
            ref="inputRef"
            v-model="draft"
            rows="1"
            class="quick-add-input"
            :placeholder="t('task.titlePlaceholder')"
            @input="autosize"
            @keydown.enter.exact.prevent="submit"
            @keydown.esc="adding = false"
            @blur="submit"
          />
        </div>
        <button v-else type="button" class="add-row" @click="beginAdd">
          <AppIcon name="plus" :size="14" /> {{ t("board.addTask") }}
        </button>
      </div>
      <div
        v-for="task in activeTasks"
        :key="task.id"
        class="drag-item"
        draggable="true"
        @dragstart="onDragStart($event, task.id)"
        @dragend="emit('dragEnd')"
      >
        <TaskCard
          :task="task"
          :preview="(props.children?.[task.id] ?? []).slice(0, 3)"
          :search-term="task.id === props.searchTaskId ? props.searchTerm : ''"
          :search-active="task.id === props.searchTaskId"
          @toggle="emit('toggle', task.id)"
          @select="emit('select', task.id)"
          @drop-on="emit('dropOnCard', task.id)"
        />
      </div>
      <p v-if="activeTasks.length === 0 && !adding && allDoneTasks.length === 0" class="empty-col">{{ t("board.emptyColumn") }}</p>
      <div v-if="allDoneTasks.length > 0" class="done-block">
        <button type="button" class="done-toggle" @click="doneOpen = !doneOpen">
          <AppIcon :name="doneOpen ? 'chevronDown' : 'chevronRight'" :size="12" />
          <span>{{ t("nav.completed") }}</span>
          <span class="done-count">{{ allDoneTasks.length }}</span>
        </button>
        <template v-if="doneOpen">
          <div v-for="task in doneTasks" :key="task.id" class="drag-item done-item">
            <TaskCard
              :task="task"
              :search-term="task.id === props.searchTaskId ? props.searchTerm : ''"
              :search-active="task.id === props.searchTaskId"
              @toggle="emit('toggle', task.id)"
              @select="emit('select', task.id)"
            />
          </div>
        </template>
      </div>
    </div>
    <div v-if="canScroll" class="col-scrollbar" :class="{ dragging, visible: scrolling }">
      <div class="thumb" :style="thumbStyle" @pointerdown.stop.prevent="startThumbDrag" />
    </div>
    </div>
  </section>
</template>

<style scoped src="../../styles/board-column.css"></style>
