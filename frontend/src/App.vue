<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { OnFileDrop, OnFileDropOff } from '../wailsjs/runtime/runtime'
import AppShell from './components/layout/AppShell.vue'
import ConnectionSidebar from './components/sidebar/ConnectionSidebar.vue'
import ModuleSidebar from './components/sidebar/ModuleSidebar.vue'
import CommandWorkbench from './components/commands/CommandWorkbench.vue'
import FileWorkbench from './components/files/FileWorkbench.vue'
import SettingsWorkbench from './components/settings/SettingsWorkbench.vue'
import TerminalArea from './components/terminal/TerminalArea.vue'
import { dispatchFileDrop } from './stores/fileDrops'
import { openSession, sessions, activeSessionId, closeSession } from './stores/sessions'
import { applySettings } from './stores/uiSettings'
import { connections, detectedHosts } from './stores/connections'
import { matchShortcut } from './stores/keyboardShortcuts'
import { isTerminalPanel } from './stores/workspace'
import type { Connection } from './stores/connections'

applySettings()

function shouldHandleShortcut(): boolean {
  return isTerminalPanel()
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (!shouldHandleShortcut()) {
    return
  }

  if (matchShortcut(event, 'tab.new')) {
    event.preventDefault()
    event.stopPropagation()
    handleNewTab()
    return
  }

  if (matchShortcut(event, 'tab.close')) {
    event.preventDefault()
    event.stopPropagation()
    handleCloseTab()
    return
  }

  if (matchShortcut(event, 'tab.next')) {
    event.preventDefault()
    event.stopPropagation()
    handleNextTab()
    return
  }

  if (matchShortcut(event, 'tab.prev')) {
    event.preventDefault()
    event.stopPropagation()
    handlePrevTab()
    return
  }
}

function handleNewTab() {
  const availableConnections: Connection[] = [
    ...connections.value,
    ...detectedHosts.value,
  ]

  if (availableConnections.length > 0) {
    handleConnect(availableConnections[0])
  }
}

function handleCloseTab() {
  if (activeSessionId.value && sessions.value.length > 0) {
    closeSession(activeSessionId.value)
  }
}

function handleNextTab() {
  if (sessions.value.length <= 1) return
  const currentIndex = sessions.value.findIndex(s => s.id === activeSessionId.value)
  if (currentIndex !== -1) {
    const nextIndex = (currentIndex + 1) % sessions.value.length
    activeSessionId.value = sessions.value[nextIndex].id
  }
}

function handlePrevTab() {
  if (sessions.value.length <= 1) return
  const currentIndex = sessions.value.findIndex(s => s.id === activeSessionId.value)
  if (currentIndex !== -1) {
    const prevIndex = (currentIndex - 1 + sessions.value.length) % sessions.value.length
    activeSessionId.value = sessions.value[prevIndex].id
  }
}

onMounted(() => {
  OnFileDrop((x, y, paths) => dispatchFileDrop(x, y, paths), false)
  window.addEventListener('keydown', handleGlobalKeydown)
})

onUnmounted(() => {
  OnFileDropOff()
  window.removeEventListener('keydown', handleGlobalKeydown)
})

async function handleConnect(conn: Connection) {
  try {
    await openSession(conn)
  } catch (e: unknown) {
    const msg = e instanceof Error ? e.message : String(e)
    alert(`Connection failed: ${msg}`)
  }
}
</script>

<template>
  <AppShell>
    <template #sidebar="{ panel }">
      <ConnectionSidebar
        v-show="panel === 'connections'"
        @connect="handleConnect"
      />
      <ModuleSidebar v-show="panel !== 'connections'" :panel="panel" />
    </template>
    <template #main="{ panel }">
      <FileWorkbench v-show="panel === 'files'" />
      <CommandWorkbench v-show="panel === 'commands'" />
      <SettingsWorkbench v-show="panel === 'settings'" />
      <TerminalArea
        v-show="panel === 'connections' || panel === 'monitor'"
        :active-panel="panel === 'monitor' ? 'monitor' : 'connections'"
      />
    </template>
  </AppShell>
</template>
