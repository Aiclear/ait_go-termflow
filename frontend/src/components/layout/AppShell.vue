<script setup lang="ts">
import ActivityRail from './ActivityRail.vue'
import { activePanel, selectActivePanel } from '../../stores/workspace'
</script>

<template>
  <div class="shell">
    <ActivityRail :active-panel="activePanel" @change="selectActivePanel" />
    <aside class="sidebar">
      <slot name="sidebar" :panel="activePanel" />
    </aside>
    <main class="main-area">
      <slot name="main" :panel="activePanel" />
    </main>
  </div>
</template>

<style scoped>
.shell {
  display: flex;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}
.sidebar {
  width: var(--sidebar-w);
  background: var(--paper-sidebar);
  border-right: 1.2px solid var(--faint);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  flex-shrink: 0;
}
.main-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--terminal-bg);
}
</style>
