<script setup lang="ts">import { computed, ref, watch } from 'vue'
import type { CommandHistoryItem } from '../../stores/commandHistory'

const props = defineProps<{
  suggestions: CommandHistoryItem[]
  visible: boolean
  prefix: string
  selectedIndex?: number
}>()

const emit = defineEmits<{
  (e: 'select', item: CommandHistoryItem): void
  (e: 'close'): void
  (e: 'navigate', direction: 'up' | 'down'): void
}>()

const localSelectedIndex = ref(0)
const listRef = ref<HTMLElement>()

const effectiveIndex = computed(() => {
  return props.selectedIndex ?? localSelectedIndex.value
})

watch(() => props.suggestions, () => {
  localSelectedIndex.value = 0
}, { immediate: true })

watch(effectiveIndex, (idx) => {
  scrollToIndex(idx)
})

function scrollToIndex(idx: number) {
  const items = listRef.value?.querySelectorAll('.autocomplete-item')
  if (!items || items.length === 0) return
  const item = items[idx] as HTMLElement
  if (item) {
    item.scrollIntoView({ block: 'nearest' })
  }
}

function selectItem(item: CommandHistoryItem) {
  emit('select', item)
}

function isSelected(idx: number): boolean {
  return idx === effectiveIndex.value
}

function getHighlightedText(command: string): string {
  if (!props.prefix) return command
  const prefix = props.prefix
  const idx = command.toLowerCase().indexOf(prefix.toLowerCase())
  if (idx === -1) return command
  const before = command.slice(0, idx)
  const match = command.slice(idx, idx + prefix.length)
  const after = command.slice(idx + prefix.length)
  return `${before}<strong>${match}</strong>${after}`
}

function handleKeyDown(event: KeyboardEvent) {
  if (!props.visible || props.suggestions.length === 0) return

  switch (event.key) {
    case 'ArrowUp':
      event.preventDefault()
      event.stopPropagation()
      emit('navigate', 'up')
      break
    case 'ArrowDown':
      event.preventDefault()
      event.stopPropagation()
      emit('navigate', 'down')
      break
    case 'Enter':
    case 'Tab':
      event.preventDefault()
      event.stopPropagation()
      if (props.suggestions[effectiveIndex.value]) {
        emit('select', props.suggestions[effectiveIndex.value])
      }
      break
    case 'Escape':
      event.preventDefault()
      event.stopPropagation()
      emit('close')
      break
  }
}

defineExpose({
  handleKeyDown,
})
</script>

<template>
  <div
    v-if="visible && suggestions.length > 0"
    class="autocomplete-popup"
    @mousedown.stop
  >
    <div class="autocomplete-header">
      <span class="autocomplete-title">Command History</span>
      <span class="autocomplete-hint">↑↓ Navigate · Enter Tab Select · Esc Close</span>
    </div>
    <div ref="listRef" class="autocomplete-list">
      <button
        v-for="(item, idx) in suggestions"
        :key="item.id"
        :class="['autocomplete-item', { selected: isSelected(idx) }]"
        type="button"
        @click="selectItem(item)"
        @mouseenter="localSelectedIndex = idx"
      >
        <span class="command-text" v-html="getHighlightedText(item.command)"></span>
        <span class="command-meta">
          <span class="use-count" v-if="item.useCount > 1">{{ item.useCount }}x</span>
        </span>
      </button>
    </div>
  </div>
</template>

<style scoped>
.autocomplete-popup {
  position: absolute;
  z-index: 1000;
  min-width: 320px;
  max-width: 480px;
  max-height: 240px;
  background: rgba(28, 27, 25, 0.98);
  border: 1.2px solid rgba(250, 248, 244, 0.24);
  border-radius: 8px;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.45);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.autocomplete-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 10px;
  border-bottom: 1px solid rgba(250, 248, 244, 0.1);
  background: rgba(250, 248, 244, 0.04);
  flex-shrink: 0;
}

.autocomplete-title {
  font-family: 'Kalam', 'Caveat', cursive;
  font-size: 12px;
  font-weight: 600;
  color: rgba(250, 248, 244, 0.6);
}

.autocomplete-hint {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  color: rgba(250, 248, 244, 0.35);
}

.autocomplete-list {
  overflow-y: auto;
  flex: 1;
  padding: 4px;
}

.autocomplete-item {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 6px 10px;
  border: none;
  background: transparent;
  border-radius: 4px;
  cursor: pointer;
  text-align: left;
  transition: background 0.1s;
}

.autocomplete-item:hover {
  background: rgba(250, 248, 244, 0.08);
}

.autocomplete-item.selected {
  background: rgba(110, 168, 255, 0.18);
  outline: 1px solid rgba(110, 168, 255, 0.4);
}

.command-text {
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
  color: rgba(250, 248, 244, 0.9);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  flex: 1;
  min-width: 0;
}

.command-text strong {
  color: #7DB7FF;
  font-weight: 600;
}

.command-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}

.use-count {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  color: rgba(250, 248, 244, 0.4);
  padding: 1px 6px;
  background: rgba(250, 248, 244, 0.06);
  border-radius: 3px;
}

.autocomplete-list::-webkit-scrollbar {
  width: 6px;
}

.autocomplete-list::-webkit-scrollbar-track {
  background: transparent;
}

.autocomplete-list::-webkit-scrollbar-thumb {
  background: rgba(250, 248, 244, 0.15);
  border-radius: 3px;
}

.autocomplete-list::-webkit-scrollbar-thumb:hover {
  background: rgba(250, 248, 244, 0.25);
}
</style>