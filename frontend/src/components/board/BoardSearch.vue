<script setup lang="ts">
// 看板顶部搜索条：在标题与正文里查找任务，命中后跳到对应列/任务，可前后切换
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import AppIcon from "../common/AppIcon.vue";
import type { BoardSearchScope, BoardSearchScopes } from "../../utils/boardSearch";

const props = defineProps<{
  query: string;
  count: number;
  index: number;
  scopes: BoardSearchScopes;
}>();
const emit = defineEmits<{
  "update:query": [value: string];
  "toggle-scope": [scope: BoardSearchScope];
  prev: [];
  next: [];
  clear: [];
  submit: [];
  first: [];
  "composition-start": [];
  "composition-end": [];
}>();

const { t } = useI18n();
const input = ref<HTMLInputElement | null>(null);
const composing = ref(false);

const hasQuery = computed(() => props.query.trim().length > 0);
const hasScope = computed(() => props.scopes.column || props.scopes.task || props.scopes.body);
const needsScope = computed(() => hasQuery.value && !hasScope.value);
const scopeOptions = computed<{ key: BoardSearchScope; label: string }[]>(() => [
  { key: "column", label: t("board.searchScopeColumn") },
  { key: "task", label: t("board.searchScopeTask") },
  { key: "body", label: t("board.searchScopeBody") },
]);
const position = computed(() => (props.count === 0 ? "0/0" : `${props.index + 1}/${props.count}`));

function onInput(event: Event) {
  // 输入法组合期间只更新输入框里的候选文字，不触发搜索定位；等 compositionend 再提交。
  if (composing.value) return;
  emit("update:query", (event.target as HTMLInputElement).value);
}

function onCompositionStart() {
  composing.value = true;
  emit("composition-start");
}

function onCompositionEnd(event: CompositionEvent) {
  composing.value = false;
  emit("composition-end");
  emit("update:query", (event.target as HTMLInputElement).value);
}

function onKey(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === "Enter") {
    // 回车可立即定位，不必等 600ms 防抖；输入法组合期间的 Enter 用于选字，不当作提交。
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
        @compositionstart="onCompositionStart"
        @compositionend="onCompositionEnd"
        @keydown="onKey"
      />
      <button v-if="hasQuery" type="button" class="icon" :title="t('common.clear')" @click="emit('clear')">
        <AppIcon name="x" :size="13" />
      </button>
    </div>
    <div class="scopes" role="group" :aria-label="t('board.searchScopeGroup')">
      <button
        v-for="option in scopeOptions"
        :key="option.key"
        type="button"
        class="scope"
        :class="{ active: props.scopes[option.key] }"
        :aria-pressed="props.scopes[option.key]"
        @click="emit('toggle-scope', option.key)"
      >
        <span class="scope-box"><AppIcon v-if="props.scopes[option.key]" name="check" :size="10" /></span>
        {{ option.label }}
      </button>
    </div>
    <kbd v-if="needsScope" class="hint">{{ t("board.searchScopeHint") }}</kbd>
    <template v-else-if="hasQuery && hasScope">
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
  flex: 0 1 auto;
  width: clamp(220px, 30vw, 460px);
  min-width: 120px;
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
.scopes {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: none;
}
.scope {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-elevated);
  color: var(--text-secondary);
  font-size: calc(12px * var(--fs-scale, 1));
  white-space: nowrap;
}
.scope:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.scope.active {
  color: var(--accent);
  border-color: color-mix(in srgb, var(--accent) 45%, var(--border));
  background: color-mix(in srgb, var(--accent) 10%, var(--bg-elevated));
}
.scope-box {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 13px;
  height: 13px;
  border: 1px solid currentColor;
  border-radius: 3px;
  line-height: 0;
}
.scope.active .scope-box {
  background: var(--accent);
  border-color: var(--accent);
  color: #fff;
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
