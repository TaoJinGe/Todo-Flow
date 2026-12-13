<script setup lang="ts">
// 兼容旧入口：托盘、全局快捷键或旧链接跳到 /settings/:section 时，
// 这里只负责把设置悬浮窗打开，然后立刻回到原来的页面。
import { onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useUiStore } from "../../stores/ui";

const route = useRoute();
const router = useRouter();
const ui = useUiStore();

onMounted(() => {
  const raw = route.params.section;
  const section = typeof raw === "string" && raw ? raw : "general";
  ui.openSettings(section);
  void router.replace("/");
});
</script>

<template>
  <div class="settings-open-route" />
</template>

<style scoped>
.settings-open-route {
  height: 100%;
}
</style>
