<script setup lang="ts">
// 任务标签编辑：显示已挂标签（可删）+ 下拉里挑已有标签或新建。
// 标签数据来自 tags store（启动时已加载），改动写回 tasks.update(tagIds)。
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import type { Task } from "../../types";
import { useTagsStore } from "../../stores/tags";
import { useTasksStore } from "../../stores/tasks";
import { taskInput } from "../../utils/inputs";
import AppIcon from "../common/AppIcon.vue";

const props = defineProps<{ task: Task }>();

const { t } = useI18n();
const tags = useTagsStore();
const tasks = useTasksStore();

const open = ref(false);
const keyword = ref("");
const inputRef = ref<HTMLInputElement | null>(null);
const rootRef = ref<HTMLElement | null>(null);

const selected = computed(() => props.task.tags ?? []);
const selectedIds = computed(() => new Set(selected.value.map((tag) => tag.id)));
const options = computed(() => {
  const key = keyword.value.trim().toLowerCase();
  if (!key) return tags.tags.filter((tag) => !selectedIds.value.has(tag.id));
  return tags.tags.filter((tag) => !selectedIds.value.has(tag.id) && tag.name.toLowerCase().includes(key));
});
const canCreate = computed(() => {
  const name = keyword.value.trim();
  if (!name) return false;
  return !tags.tags.some((tag) => tag.name.toLowerCase() === name.toLowerCase());
});

async function apply(tagIds: string[]) {
  await tasks.update(taskInput({ id: props.task.id, tagIds }));
}

async function removeTag(id: string) {
  await apply(selected.value.filter((tag) => tag.id !== id).map((tag) => tag.id));
}

async function addTag(id: string) {
  await apply([...selected.value.map((tag) => tag.id), id]);
  keyword.value = "";
  await nextTick();
  inputRef.value?.focus();
}

async function createAndAdd() {
  const name = keyword.value.trim();
  if (!name) return;
  const created = await tags.create({ id: "", name, color: null });
  await addTag(created.id);
  close();
}

async function toggleOpen() {
  open.value = !open.value;
  if (!open.value) return;
  await nextTick();
  inputRef.value?.focus();
}

function close() {
  open.value = false;
  keyword.value = "";
}

// 点面板外任意处关闭下拉，避免浮层挡着正文
function onDocDown(event: PointerEvent) {
  if (!open.value) return;
  const target = event.target as Node | null;
  if (target && rootRef.value?.contains(target)) return;
  close();
}

onMounted(() => document.addEventListener("pointerdown", onDocDown, true));
onBeforeUnmount(() => document.removeEventListener("pointerdown", onDocDown, true));
</script>

<template>
  <div ref="rootRef" class="tags-row">
    <span v-for="tag in selected" :key="tag.id" class="chip" :style="{ color: tag.color || undefined, borderColor: tag.color || undefined }">
      {{ tag.name }}
      <button type="button" class="chip-x" :title="t('task.removeTag')" @click="removeTag(tag.id)">
        <AppIcon name="x" :size="10" />
      </button>
    </span>
    <div class="add-wrap">
      <button type="button" class="add-tag" @click="toggleOpen">
        <AppIcon name="plus" :size="12" />
        {{ t("task.addTag") }}
      </button>
      <div v-if="open" class="pop">
        <input
          ref="inputRef"
          v-model="keyword"
          class="search"
          type="text"
          :placeholder="t('task.tagPlaceholder')"
          @keydown.esc="close"
          @keydown.enter.prevent="canCreate ? createAndAdd() : (options[0] && addTag(options[0].id))"
        />
        <div class="list">
          <button v-for="tag in options" :key="tag.id" type="button" class="item" @click="addTag(tag.id)">
            <span class="dot" :style="{ background: tag.color || 'var(--text-muted)' }" />
            {{ tag.name }}
          </button>
          <button v-if="canCreate" type="button" class="item create" @click="createAndAdd">
            <AppIcon name="plus" :size="12" />
            {{ t("task.createTag", { name: keyword.trim() }) }}
          </button>
          <p v-if="!options.length && !canCreate" class="empty">{{ t("task.noTags") }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tags-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  position: relative;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 4px 0 8px;
  border: 1px solid var(--border);
  border-radius: 999px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-secondary);
}
.chip-x {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border-radius: 999px;
  color: var(--text-muted);
}
.chip-x:hover {
  background: var(--bg-hover);
  color: var(--danger);
}
.add-wrap {
  position: relative;
}
.add-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 24px;
  padding: 0 8px;
  border-radius: 999px;
  border: 1px dashed var(--border);
  color: var(--text-muted);
  font-size: calc(11px * var(--fs-scale, 1));
}
.add-tag:hover {
  color: var(--accent);
  border-color: var(--accent);
}
.pop {
  position: absolute;
  left: 0;
  top: 28px;
  z-index: 20;
  width: 200px;
  padding: 6px;
  border: 1px solid var(--border);
  border-radius: 10px;
  background: var(--bg-elevated);
  box-shadow: var(--shadow-md);
}
.search {
  width: 100%;
  height: 26px;
  padding: 0 8px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--bg);
  font-size: calc(12px * var(--fs-scale, 1));
}
.list {
  max-height: 180px;
  overflow-y: auto;
  margin-top: 4px;
}
.item {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 100%;
  padding: 5px 6px;
  border-radius: 6px;
  font-size: calc(12px * var(--fs-scale, 1));
  color: var(--text-secondary);
  text-align: left;
}
.item:hover {
  background: var(--bg-hover);
  color: var(--text);
}
.item .dot {
  width: 8px;
  height: 8px;
  border-radius: 999px;
  flex: none;
}
.item.create {
  color: var(--accent);
}
.empty {
  margin: 6px;
  font-size: calc(11px * var(--fs-scale, 1));
  color: var(--text-muted);
}
</style>
