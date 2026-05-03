<script setup lang="ts">
import { computed, ref, watch, onMounted, onUnmounted } from 'vue'
import { sessions, activeSessionId, closeSession } from '../../stores/sessions'
import {
  broadcastGroups,
  activeGroupId,
  getGroupForSession,
  getGroupMembers,
  isSessionBroadcastEnabled,
  createGroup,
  deleteGroup,
  renameGroup,
  addSessionToGroup,
  removeSessionFromGroup,
} from '../../stores/broadcastGroups'
import TerminalTab from './TerminalTab.vue'
import XTerminal from './XTerminal.vue'
import QuickCommandBar from '../commands/QuickCommandBar.vue'
import SftpDrawer from './SftpDrawer.vue'
import MonitorPanel from './MonitorPanel.vue'
import { terminalStyle } from '../../stores/uiSettings'
import { filePathRequest, monitorOpen, openFiles, openMonitor, sftpOpen } from '../../stores/workspace'
import { sendCommandToSession } from '../../stores/terminalBridge'

const props = defineProps<{ activePanel?: string }>()

const activeSession = computed(() =>
  sessions.value.find(s => s.id === activeSessionId.value) ?? null
)

const activeGroup = computed(() => {
  if (!activeSessionId.value) return undefined
  return getGroupForSession(activeSessionId.value)
})

const connectedSessions = computed(() =>
  sessions.value.filter(s => s.connected)
)

const splitMode = ref(false)
const commandDraft = ref('')
const quickPanelHeight = ref(116)
const monitorMode = computed(() => props.activePanel === 'monitor')

const groupMenuOpen = ref(false)
const newGroupName = ref('')
const editingGroupId = ref<string | null>(null)
const editingGroupName = ref('')
const groupMenuRef = ref<HTMLElement | null>(null)

function handleClickOutside(event: MouseEvent) {
  if (groupMenuRef.value && !groupMenuRef.value.contains(event.target as Node)) {
    closeGroupMenu()
  }
}

const visibleSessionIds = computed(() => {
  if (!splitMode.value || sessions.value.length <= 1) {
    return activeSessionId.value ? [activeSessionId.value] : []
  }
  const active = activeSessionId.value ?? sessions.value[0]?.id
  const secondary = sessions.value.find(s => s.id !== active)?.id
  return [active, secondary].filter(Boolean) as string[]
})

watch(() => props.activePanel, (panel) => {
  if (panel === 'files') {
    openFiles()
  }
  if (panel === 'monitor') {
    openMonitor()
  }
})

watch(groupMenuOpen, (open) => {
  if (!open) {
    editingGroupId.value = null
    editingGroupName.value = ''
    newGroupName.value = ''
  }
})

function submitCommandDraft() {
  const command = commandDraft.value.trim()
  if (!command || !activeSession.value?.connected) return
  if (sendCommandToSession(activeSession.value.id, command, true)) {
    commandDraft.value = ''
  }
}

function startQuickPanelResize(event: PointerEvent) {
  event.preventDefault()
  const startY = event.clientY
  const startHeight = quickPanelHeight.value

  function resize(moveEvent: PointerEvent) {
    const delta = startY - moveEvent.clientY
    quickPanelHeight.value = Math.min(260, Math.max(82, startHeight + delta))
  }

  function stopResize() {
    window.removeEventListener('pointermove', resize)
    window.removeEventListener('pointerup', stopResize)
  }

  window.addEventListener('pointermove', resize)
  window.addEventListener('pointerup', stopResize)
}

function resetQuickPanelHeight() {
  quickPanelHeight.value = 116
}

function toggleGroupMenu() {
  groupMenuOpen.value = !groupMenuOpen.value
}

function closeGroupMenu() {
  groupMenuOpen.value = false
}

function handleCreateGroup() {
  const name = newGroupName.value.trim() || `Group ${broadcastGroups.value.length + 1}`
  const group = createGroup(name)
  if (activeSessionId.value) {
    addSessionToGroup(activeSessionId.value, group.id)
  }
  newGroupName.value = ''
  closeGroupMenu()
}

function handleAddSessionToGroup(groupId: string) {
  if (activeSessionId.value) {
    addSessionToGroup(activeSessionId.value, groupId)
  }
  closeGroupMenu()
}

function handleRemoveFromGroup() {
  if (activeSessionId.value) {
    removeSessionFromGroup(activeSessionId.value)
  }
  closeGroupMenu()
}

function handleDeleteGroup(groupId: string) {
  if (window.confirm('Delete this broadcast group?')) {
    deleteGroup(groupId)
  }
}

function startEditGroup(groupId: string, groupName: string) {
  editingGroupId.value = groupId
  editingGroupName.value = groupName
}

function saveEditGroup() {
  if (editingGroupId.value && editingGroupName.value.trim()) {
    renameGroup(editingGroupId.value, editingGroupName.value.trim())
  }
  editingGroupId.value = null
  editingGroupName.value = ''
}

function cancelEditGroup() {
  editingGroupId.value = null
  editingGroupName.value = ''
}

function getActiveGroupMembers() {
  if (!activeSessionId.value) return []
  const memberIds = getGroupMembers(activeSessionId.value)
  return memberIds.map(id => sessions.value.find(s => s.id === id)).filter(Boolean)
}

function sessionInGroup(sessionId: string, groupId: string): boolean {
  const group = broadcastGroups.value.find(g => g.id === groupId)
  return group?.sessionIds.includes(sessionId) ?? false
}

onMounted(() => {
  document.addEventListener('mousedown', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', handleClickOutside)
})
</script>

<template>
  <div class="term-area" :style="terminalStyle">
    <div class="group-menu-wrap" ref="groupMenuRef">
      <button
        :class="['group-btn', { active: groupMenuOpen, hasGroup: !!activeGroup }]"
        :style="activeGroup ? { borderColor: activeGroup.color } : {}"
        :title="activeGroup ? `Broadcast Group: ${activeGroup.name}` : 'Manage broadcast groups'"
        :disabled="connectedSessions.length < 2"
        @click="toggleGroupMenu"
      >
        <span v-if="activeGroup" class="group-dot" :style="{ background: activeGroup.color }"></span>
        <span v-else>📡</span>
      </button>
      <div v-if="groupMenuOpen" class="group-menu">
        <div class="group-menu-header">
          <span class="menu-title">Broadcast Groups</span>
          <span class="menu-hint">Requires 2+ connected sessions</span>
        </div>

        <div v-if="activeGroup" class="group-menu-section">
          <div class="section-label">Active Group</div>
          <div class="group-item active-group-item">
            <span class="group-color-dot" :style="{ background: activeGroup.color }"></span>
            <div class="group-info">
              <span class="group-name">{{ activeGroup.name }}</span>
              <span class="group-count">{{ getActiveGroupMembers().length }} sessions</span>
            </div>
            <button
              class="group-action-btn"
              title="Leave group"
              @click.stop="handleRemoveFromGroup"
            >
              ✕
            </button>
          </div>
          <div class="group-members-list">
            <div
              v-for="member in getActiveGroupMembers()"
              :key="member!.id"
              class="group-member-item"
            >
              <span class="member-dot" :class="`env-${member!.env}`"></span>
              <span class="member-name">{{ member!.connectionName }}</span>
              <span
                v-if="isSessionBroadcastEnabled(member!.id)"
                class="member-status"
                title="Broadcast enabled"
              >
                📡
              </span>
              <span
                v-else
                class="member-status muted"
                title="Broadcast disabled"
              >
                🔇
              </span>
            </div>
          </div>
        </div>

        <div v-if="broadcastGroups.length > 0" class="group-menu-section">
          <div class="section-label">Existing Groups</div>
          <div
            v-for="group in broadcastGroups"
            :key="group.id"
            class="group-item"
          >
            <span class="group-color-dot" :style="{ background: group.color }"></span>
            <template v-if="editingGroupId === group.id">
              <input
                v-model="editingGroupName"
                class="group-name-input"
                @keyup.enter="saveEditGroup"
                @keyup.esc="cancelEditGroup"
                @click.stop
                autofocus
              />
              <button class="group-action-btn" title="Save" @click.stop="saveEditGroup">✓</button>
              <button class="group-action-btn" title="Cancel" @click.stop="cancelEditGroup">✕</button>
            </template>
            <template v-else>
              <div class="group-info" @click="handleAddSessionToGroup(group.id)">
                <span class="group-name">{{ group.name }}</span>
                <span class="group-count">{{ group.sessionIds.length }} sessions</span>
              </div>
              <button
                v-if="activeSessionId && sessionInGroup(activeSessionId, group.id)"
                class="group-action-btn"
                title="Current"
                disabled
              >
                ●
              </button>
              <button
                class="group-action-btn"
                title="Rename group"
                @click.stop="startEditGroup(group.id, group.name)"
              >
                ✎
              </button>
              <button
                class="group-action-btn danger"
                title="Delete group"
                @click.stop="handleDeleteGroup(group.id)"
              >
                🗑
              </button>
            </template>
          </div>
        </div>

        <div class="group-menu-section">
          <div class="section-label">Create New Group</div>
          <div class="create-group-row">
            <input
              v-model="newGroupName"
              class="group-name-input"
              placeholder="Group name..."
              @keyup.enter="handleCreateGroup"
            />
            <button
              class="create-group-btn"
              :disabled="connectedSessions.length < 2"
              @click="handleCreateGroup"
            >
              + Create
            </button>
          </div>
        </div>

        <div v-if="connectedSessions.length < 2" class="group-menu-hint">
          Open at least 2 connections to use broadcast groups
        </div>
      </div>
    </div>

    <div class="tab-bar">
      <TerminalTab
        v-for="s in sessions"
        :key="s.id"
        :session="s"
        :active="s.id === activeSessionId"
        @activate="activeSessionId = s.id"
        @close="closeSession(s.id)"
      />
      <div v-if="sessions.length === 0" class="tab-hint wf-label">
        Double-click a connection to open a session
      </div>
      <div class="tab-spacer" />
      <div class="tab-actions">
        <button
          :class="['tab-action-btn', { active: splitMode }]"
          title="Split terminals"
          :disabled="sessions.length < 2"
          @click="splitMode = !splitMode"
        >
          ||
        </button>
        <button
          :class="['tab-action-btn', { active: sftpOpen }]"
          title="Remote files"
          @click="sftpOpen = !sftpOpen"
        >
          Files
        </button>
        <button
          :class="['tab-action-btn', { active: monitorOpen }]"
          title="Remote monitor"
          @click="monitorOpen = !monitorOpen"
        >
          CPU
        </button>
      </div>
    </div>

    <div class="workspace">
      <MonitorPanel
        v-if="monitorMode"
        mode="dashboard"
        :session-id="activeSession?.id ?? null"
        :session-name="activeSession?.connectionName"
      />
      <div
        v-show="!monitorMode"
        :class="['terminal-wrap', { split: splitMode && visibleSessionIds.length > 1 }]"
      >
        <XTerminal
          v-for="s in sessions"
          v-show="visibleSessionIds.includes(s.id)"
          :key="s.id"
          class="terminal-pane"
          :session-id="s.id"
        />
        <div v-if="sessions.length === 0" class="empty-terminal">
          <div class="empty-inner">
            <div class="empty-icon">[]</div>
            <div class="wf-label" style="font-size:18px;font-weight:600;color:rgba(250,248,244,0.4)">
              Welcome to TermFlow
            </div>
            <div class="wf-label" style="font-size:13px;margin-top:8px;color:rgba(250,248,244,0.2)">
              Select a connection from the sidebar to begin
            </div>
          </div>
        </div>
      </div>
      <SftpDrawer
        v-if="sftpOpen"
        :session-id="activeSession?.id ?? null"
        :session-name="activeSession?.connectionName"
        :path-request="filePathRequest"
        @close="sftpOpen = false"
      />
      <MonitorPanel
        v-if="monitorOpen && !monitorMode"
        :session-id="activeSession?.id ?? null"
        :session-name="activeSession?.connectionName"
        @close="monitorOpen = false"
      />
    </div>

    <section
      v-if="!monitorMode"
      class="quick-panel"
      :style="{ height: `${quickPanelHeight}px` }"
    >
      <div
        class="quick-panel-resizer"
        title="Drag to resize quick commands"
        @pointerdown="startQuickPanelResize"
        @dblclick="resetQuickPanelHeight"
      >
        <span />
      </div>
      <form v-if="activeSession" class="command-entry" @submit.prevent="submitCommandDraft">
        <span class="entry-prefix">{{ activeSession.connectionName }}</span>
        <input
          v-model="commandDraft"
          :disabled="!activeSession.connected"
          spellcheck="false"
          autocomplete="off"
          :placeholder="activeSession.connected ? 'Paste or type a command, edit it, then press Enter' : 'Session is closed'"
        />
        <button type="submit" :disabled="!activeSession.connected || !commandDraft.trim()">Run</button>
      </form>
      <QuickCommandBar :active-session="activeSession" />
    </section>

    <div class="status-bar">
      <template v-if="activeSession">
        <span class="env-dot" :class="`env-${activeSession.env}`" />
        <span class="status-text">{{ activeSession.connected ? 'connected' : 'disconnected' }}</span>
        <span class="status-sep">/</span>
        <span class="status-text">{{ activeSession.connectionName }}</span>
        <template v-if="activeGroup">
          <span class="status-sep">/</span>
          <span class="group-status">
            <span class="group-dot-small" :style="{ background: activeGroup.color }"></span>
            {{ activeGroup.name }}
          </span>
        </template>
        <div class="status-spacer" />
        <span class="status-text">heartbeat 60s</span>
        <span class="status-sep">/</span>
        <span class="status-text">utf-8</span>
      </template>
      <template v-else>
        <span class="status-text">TermFlow</span>
        <div class="status-spacer" />
        <span class="status-text">{{ sessions.length }} session{{ sessions.length !== 1 ? 's' : '' }}</span>
      </template>
    </div>
  </div>
</template>

<style scoped>
.term-area {
  display: flex;
  flex-direction: column;
  height: 100%;
  overflow: hidden;
  position: relative;
}
.group-menu-wrap {
  position: absolute;
  top: 0;
  right: 10px;
  z-index: 1000;
  display: flex;
  align-items: center;
  height: var(--tab-h);
}
.group-btn {
  min-width: 26px;
  height: 26px;
  padding: 0 7px;
  border: none;
  background: transparent;
  cursor: pointer;
  border-radius: 4px;
  font-size: 11px;
  color: var(--pencil);
  display: flex;
  align-items: center;
  justify-content: center;
}
.group-btn:hover:not(:disabled) {
  background: rgba(43,42,40,0.06);
  color: var(--ink);
}
.group-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}
.group-btn.active {
  background: var(--highlight);
  color: var(--ink);
  border: 1.2px solid var(--ink);
}
.group-btn.hasGroup {
  border: 1.5px solid;
  border-style: dashed;
}
.group-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
}
.group-menu {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 4px;
  min-width: 260px;
  max-width: 320px;
  background: var(--paper);
  border: 1.2px solid var(--ink);
  border-radius: 6px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.3);
  z-index: 9999;
  padding: 8px;
}
.group-menu-header {
  display: flex;
  flex-direction: column;
  padding: 4px 8px 8px;
  border-bottom: 1px solid var(--faint);
  margin-bottom: 8px;
}
.menu-title {
  font-family: 'Caveat', cursive;
  font-size: 15px;
  font-weight: 700;
  color: var(--ink);
}
.menu-hint {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  color: var(--pencil);
  opacity: 0.6;
  margin-top: 2px;
}
.group-menu-section {
  margin-bottom: 8px;
}
.section-label {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  color: var(--pencil);
  opacity: 0.7;
  padding: 4px 8px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.group-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 4px;
  cursor: pointer;
  transition: background 0.1s;
}
.group-item:hover {
  background: var(--highlight);
}
.group-item.active-group-item {
  background: rgba(43,42,40,0.04);
  border: 1px dashed var(--faint);
}
.group-color-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  flex-shrink: 0;
}
.group-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
.group-name {
  font-family: 'Caveat', cursive;
  font-size: 14px;
  font-weight: 600;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.group-count {
  font-family: 'JetBrains Mono', monospace;
  font-size: 10px;
  color: var(--pencil);
  opacity: 0.6;
}
.group-action-btn {
  width: 20px;
  height: 20px;
  border: none;
  background: transparent;
  cursor: pointer;
  font-size: 10px;
  color: var(--pencil);
  border-radius: 3px;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0.6;
  flex-shrink: 0;
}
.group-action-btn:hover {
  opacity: 1;
  background: rgba(43,42,40,0.08);
}
.group-action-btn.danger:hover {
  color: var(--env-prod);
}
.group-action-btn:disabled {
  opacity: 0.3;
  cursor: default;
}
.group-name-input {
  flex: 1;
  min-width: 0;
  height: 24px;
  border: 1.2px solid var(--ink);
  border-radius: 3px;
  background: var(--paper);
  color: var(--ink);
  padding: 0 8px;
  font-family: 'Caveat', cursive;
  font-size: 14px;
  outline: none;
}
.group-name-input::placeholder {
  color: var(--pencil);
  opacity: 0.5;
}
.create-group-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px;
}
.create-group-btn {
  height: 26px;
  padding: 0 12px;
  border: 1.2px solid var(--ink);
  border-radius: 4px;
  background: transparent;
  color: var(--ink);
  cursor: pointer;
  font-family: 'Caveat', cursive;
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
}
.create-group-btn:hover:not(:disabled) {
  background: var(--highlight);
}
.create-group-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}
.group-members-list {
  margin-top: 4px;
  padding-left: 18px;
}
.group-member-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  border-radius: 3px;
}
.group-member-item:hover {
  background: rgba(43,42,40,0.04);
}
.member-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  flex-shrink: 0;
}
.member-name {
  flex: 1;
  font-family: 'JetBrains Mono', monospace;
  font-size: 11px;
  color: var(--ink);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.member-status {
  font-size: 10px;
  opacity: 0.8;
}
.member-status.muted {
  opacity: 0.3;
}
.group-menu-hint {
  padding: 8px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 11px;
  color: var(--pencil);
  opacity: 0.6;
  text-align: center;
}
.tab-bar {
  display: flex;
  height: var(--tab-h);
  background: var(--paper-tabbar);
  border-bottom: 1.2px solid var(--faint);
  overflow-x: auto;
  flex-shrink: 0;
  align-items: stretch;
}
.tab-hint {
  display: flex;
  align-items: center;
  padding: 0 16px;
  color: var(--pencil);
  font-size: 13px;
}
.tab-spacer { flex: 1; }
.tab-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 10px;
  flex-shrink: 0;
  margin-right: 36px;
}
.tab-action-btn {
  min-width: 26px;
  height: 26px;
  padding: 0 7px;
  border: none;
  background: transparent;
  cursor: pointer;
  border-radius: 4px;
  font-size: 11px;
  color: var(--pencil);
  display: flex;
  align-items: center;
  justify-content: center;
}
.tab-action-btn:hover {
  background: rgba(43,42,40,0.06);
  color: var(--ink);
}
.tab-action-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}
.tab-action-btn.active {
  background: var(--highlight);
  color: var(--ink);
  border: 1.2px solid var(--ink);
}
.workspace {
  flex: 1;
  display: flex;
  min-height: 0;
  position: relative;
  overflow: hidden;
}
.terminal-wrap {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background: var(--terminal-bg);
}
.terminal-wrap.split {
  flex-direction: row;
  gap: 1px;
  background: var(--faint);
}
.terminal-wrap.split .terminal-pane {
  min-width: 0;
  flex: 1;
  background: var(--terminal-bg);
}
.empty-terminal {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
.empty-inner {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}
.empty-icon {
  font-size: 48px;
  color: rgba(250,248,244,0.08);
  margin-bottom: 8px;
}
.quick-panel {
  display: flex;
  flex-direction: column;
  min-height: 82px;
  max-height: 260px;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--paper-tabbar);
  border-top: 1.2px solid var(--faint);
}
.quick-panel-resizer {
  height: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: ns-resize;
  flex-shrink: 0;
}
.quick-panel-resizer span {
  width: 48px;
  height: 3px;
  border-radius: 6px;
  background: var(--faint);
}
.quick-panel-resizer:hover span {
  background: var(--pencil);
}
.command-entry {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-top: none;
  background: var(--paper-tabbar);
  flex-shrink: 0;
}
.entry-prefix {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--pencil);
  font-family: 'JetBrains Mono', monospace;
  font-size: 11px;
}
.command-entry input {
  min-width: 0;
  height: 30px;
  border: 1.2px dashed var(--pencil);
  border-radius: var(--radius);
  background: rgba(250, 248, 244, 0.62);
  color: var(--ink);
  outline: none;
  padding: 0 10px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
}
.command-entry input:focus {
  border-color: var(--ink);
  background: var(--paper);
}
.command-entry button {
  height: 30px;
  padding: 0 12px;
  border: 1.2px solid var(--ink);
  border-radius: var(--radius);
  background: transparent;
  color: var(--ink);
  cursor: pointer;
  font-family: 'Caveat', cursive;
  font-weight: 700;
}
.command-entry button:hover:not(:disabled) {
  background: var(--highlight);
}
.command-entry button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}
.status-bar {
  height: var(--status-h);
  background: var(--paper-status);
  border-top: 1.2px solid var(--faint);
  display: flex;
  align-items: center;
  padding: 0 12px;
  gap: 8px;
  flex-shrink: 0;
}
.env-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}
.env-prod { background: var(--env-prod); }
.env-stg  { background: var(--env-stg); }
.env-dev  { background: var(--env-dev); }
.status-text {
  font-family: 'Caveat', cursive;
  font-size: 13px;
  color: var(--pencil);
}
.status-sep {
  font-family: 'Caveat', cursive;
  font-size: 13px;
  color: var(--faint);
}
.group-status {
  display: flex;
  align-items: center;
  gap: 4px;
  font-family: 'Caveat', cursive;
  font-size: 13px;
  color: var(--ink);
}
.group-dot-small {
  width: 6px;
  height: 6px;
  border-radius: 50%;
}
.status-spacer { flex: 1; }
</style>
