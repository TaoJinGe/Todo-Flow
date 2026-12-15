<script setup lang="ts">
// 看板顶部搜索条：在标题与正文里查找任务，命中后跳到对应列/任务，可前后切换
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{
  query: string;
  count: number;
  index: number;
  pending?: boolean;
}>();
const emit = defineEmits<{
  "update:query": [value: string];
  prev: [];
  next: [];
  clear: [];
  submit: [];
  first: [];
}>();

const { t } = useI18n();
const input = ref<HTMLInputElement | null>(null);

const hasQuery = computed(() => props.query.trim().length > 0);
const position = computed(() => (props.count === 0 ? "0/0" : `${props.index + 1}/${props.count}`));

function onInput(event: Event) {
  emit("update:query", (event.target as HTMLInputElement).value);
}

function onKey(event: KeyboardEvent) {
  if (event.key === "Enter") {
    // 回车才开始搜索（打字过程中不跳转）
    event.preventDefault();
    emit("submit");
  } else if (event.key === "Escape") {
    emit("clear");
    input.value?.blur();
  }
}
</script>

<template>
  <div class="board-search">
    <div class="box">
      <AppIcon name="search" :size="14" />
      <input
        ref="input"
        :value="props.query"
        type="text"
        class="input"
        :placeholder="t('board.searchPlaceholder')"
        @input="onInput"
        @keydown="onKey"
      />
      <button v-if="hasQuery" type="button" class="icon" :title="t('common.clear')" @click="emit('clear')">
        <AppIcon name="x" :size="13" />
      </button>
    </div>
    <kbd v-if="props.pending" class="hint">{{ t("board.searchHint") }}</kbd>
    <template v-else-if="hasQuery">
      <span class="counter">{{ position }}</span>
      <button type="button" class="icon" :title="t('board.searchPrev')" :disabled="count === 0" @click="emit('prev')">
        <AppIcon name="chevronLeft" :size="14" />
      </button>
      <button type="button" class="icon" :title="t('board.searchNext')" :disabled="count === 0" @click="emit('next')">
        <AppIcon name="chevronRight" :size="14" />
      </button>
      <button type="button" class="first-btn" :title="t('board.searchFirst')" :disabled="count === 0" @click="emit('first')">
        « {{ t("board.searchFirstLabel") }}
      </button>
    </template>
  </div>
</template>

<style scoped>
.board-search {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.box {
  display: flex;
  align-items: center;
  gap: 8px;
  width: clamp(220px, 30vw, 460px);
  height: 38px;
  padding: 0 12px;
  border-radius: 12px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-muted);
  box-shadow: var(--shadow-sm);
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}
.box:hover {
  border-color: var(--text-muted);
}
.box:focus-within {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 18%, transparent);
  color: var(--accent);
}
.input {
  flex: 1;
  min-width: 0;
  border: none;
  outline: none;
  box-shadow: none;
  background: transparent;
  /* 与左侧图标留一点距离，光标不再压在占位文字上 */
  padding: 0 2px;
  font-size: calc(14px * var(--fs-scale, 1));
  line-height: 22px;
  color: var(--text);
  caret-color: var(--accent);
}
/* 聚焦后隐藏占位提示：光标和灰字不再重叠 */
.input:focus::placeholder {
  color: transparent;
}
.hint {
  font-family: inherit;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
  background: var(--bg-hover);
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 2px 7px;
  white-space: nowrap;
  animation: tf-hint-in 0.18s ease;
}
@keyframes tf-hint-in {
  from {
    opacity: 0;
    transform: translateY(-2px);
  }
}
.counter {
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-muted);
  min-width: 38px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}
.icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 8px;
  color: var(--text-muted);
}
.icon:hover:not(:disabled) {
  background: var(--bg-hover);
  color: var(--text);
}
/* 「回到第一条」放在翻页按钮最右侧，带文字说明 */
.first-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  padding: 0 10px;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: var(--bg-elevated);
  color: var(--text-secondary);
  font-size: calc(12px * var(--fs-scale, 1));
  white-space: nowrap;
}
.first-btn:hover:not(:disabled) {
  background: var(--bg-hover);
  color: var(--text);
}
.first-btn:disabled {
  opacity: 0.4;
  cursor: default;
}
.icon:disabled {
  opacity: 0.35;
  cursor: default;
}
</style>
