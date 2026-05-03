<script setup lang="ts">
import { computed } from 'vue'
import type { Session } from '../../stores/sessions'
import { getGroupForSession, isSessionBroadcastEnabled, toggleSessionBroadcast } from '../../stores/broadcastGroups'

const props = defineProps<{ session: Session; active: boolean }>()
const emit = defineEmits<{
  (e: 'activate'): void
  (e: 'close'): void
  (e: 'toggleBroadcast'): void
}>()

const envColors: Record<string, string> = {
  prod: 'var(--env-prod)',
  stg:  'var(--env-stg)',
  dev:  'var(--env-dev)',
}

const group = computed(() => getGroupForSession(props.session.id))
const broadcastEnabled = computed(() => isSessionBroadcastEnabled(props.session.id))
const hasGroup = computed(() => group.value !== undefined)

function toggleBroadcast(event: MouseEvent) {
  event.stopPropagation()
  toggleSessionBroadcast(props.session.id)
  emit('toggleBroadcast')
}
</script>

<template>
  <button :class="['tab', { active }]" @click="emit('activate')">
    <span
      v-if="hasGroup"
      class="tab-group-indicator"
      :style="{ background: group!.color }"
      :title="`Group: ${group!.name}`"
    />
    <span class="tab-dot" :style="{ background: envColors[session.env] ?? 'var(--pencil)' }" />
    <span class="tab-name">{{ session.connectionName }}</span>
    <span v-if="!session.connected" class="tab-state">closed</span>
    <button
      v-if="hasGroup && session.connected"
      type="button"
      :class="['tab-broadcast-btn', { enabled: broadcastEnabled }]"
      :title="broadcastEnabled ? 'Broadcast enabled - click to disable' : 'Broadcast disabled - click to enable'"
      @click.stop="toggleBroadcast"
    >
      {{ broadcastEnabled ? '📡' : '🔇' }}
    </button>
    <span class="tab-close" @click.stop="emit('close')">×</span>
  </button>
</template>

<style scoped>
.tab {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
  height: var(--tab-h);
  border: none;
  border-right: 1.2px solid var(--faint);
  border-bottom: 1.2px solid var(--faint);
  background: transparent;
  color: var(--pencil);
  cursor: pointer;
  white-space: nowrap;
  font-family: 'Caveat', cursive;
  font-size: 15px;
  transition: background 0.1s;
  margin-bottom: -1px;
  border-radius: 6px 6px 0 0;
}
.tab:hover { background: rgba(43,42,40,0.05); color: var(--ink); }
.tab.active {
  background: var(--paper);
  color: var(--ink);
  border: 1.2px solid var(--ink);
  border-bottom: 2px solid var(--paper);
  font-weight: 600;
}
.tab-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}
.tab-group-indicator {
  width: 4px;
  height: 16px;
  border-radius: 2px;
  flex-shrink: 0;
}
.tab-close {
  margin-left: 4px;
  opacity: 0.35;
  font-size: 16px;
  line-height: 1;
  font-family: 'JetBrains Mono', monospace;
}
.tab-broadcast-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 10px;
  opacity: 0.4;
  border-radius: 3px;
  padding: 0;
  margin-left: 2px;
  transition: opacity 0.1s;
}
.tab-broadcast-btn:hover {
  opacity: 0.8;
  background: rgba(43,42,40,0.08);
}
.tab-broadcast-btn.enabled {
  opacity: 0.9;
}
.tab-broadcast-btn.enabled:hover {
  opacity: 1;
}
.tab-state {
  color: var(--env-prod);
  font-family: 'JetBrains Mono', monospace;
  font-size: 9px;
  text-transform: uppercase;
}
.tab-close:hover { opacity: 1; }
</style>
