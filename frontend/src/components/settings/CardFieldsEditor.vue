<script setup lang="ts">
// 卡片字段多选：写入 appearance.cardFields（JSON 字符串数组）。
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { MultiOption } from "./catalog";
import SettingMulti from "./SettingMulti.vue";

const { t, locale } = useI18n();

// 标签功能已移除（v0.2.63），卡片字段只剩日期、优先级、子任务进度
const fields = ["date", "priority", "subtasks"] as const;

const options = computed<MultiOption[]>(() => {
  void locale.value;
  return fields.map((value) => ({ value, label: t(`settings.options.cardField.${value}`) }));
});
</script>

<template>
  <SettingMulti setting-key="appearance.cardFields" :options="options" />
</template>
