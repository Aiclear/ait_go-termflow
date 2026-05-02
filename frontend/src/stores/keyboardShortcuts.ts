import { ref } from 'vue'

export type ShortcutAction =
  | 'tab.new'
  | 'tab.close'
  | 'tab.next'
  | 'tab.prev'
  | 'terminal.copy'
  | 'terminal.paste'
  | 'terminal.clear'
  | 'terminal.selectAll'

export interface ShortcutConfig {
  action: ShortcutAction
  key: string
  ctrlKey: boolean
  shiftKey: boolean
  altKey: boolean
  metaKey: boolean
  enabled: boolean
}

export interface ShortcutGroup {
  label: string
  actions: ShortcutAction[]
}

export const shortcutGroups: ShortcutGroup[] = [
  {
    label: 'Tab Management',
    actions: ['tab.new', 'tab.close', 'tab.next', 'tab.prev'],
  },
  {
    label: 'Terminal',
    actions: ['terminal.copy', 'terminal.paste', 'terminal.clear', 'terminal.selectAll'],
  },
]

const actionLabels: Record<ShortcutAction, string> = {
  'tab.new': 'New Tab',
  'tab.close': 'Close Tab',
  'tab.next': 'Next Tab',
  'tab.prev': 'Previous Tab',
  'terminal.copy': 'Copy Selection',
  'terminal.paste': 'Paste from Clipboard',
  'terminal.clear': 'Clear Terminal',
  'terminal.selectAll': 'Select All',
}

export function getActionLabel(action: ShortcutAction): string {
  return actionLabels[action] ?? action
}

const defaultShortcuts: ShortcutConfig[] = [
  { action: 'tab.new', key: 'T', ctrlKey: true, shiftKey: true, altKey: false, metaKey: false, enabled: true },
  { action: 'tab.close', key: 'W', ctrlKey: true, shiftKey: false, altKey: false, metaKey: false, enabled: true },
  { action: 'tab.next', key: 'Tab', ctrlKey: true, shiftKey: false, altKey: false, metaKey: false, enabled: true },
  { action: 'tab.prev', key: 'Tab', ctrlKey: true, shiftKey: true, altKey: false, metaKey: false, enabled: true },
  { action: 'terminal.copy', key: 'C', ctrlKey: true, shiftKey: true, altKey: false, metaKey: false, enabled: true },
  { action: 'terminal.paste', key: 'V', ctrlKey: true, shiftKey: true, altKey: false, metaKey: false, enabled: true },
  { action: 'terminal.clear', key: 'K', ctrlKey: true, shiftKey: false, altKey: false, metaKey: false, enabled: true },
  { action: 'terminal.selectAll', key: 'A', ctrlKey: true, shiftKey: false, altKey: false, metaKey: false, enabled: true },
]

const storageKey = 'termflow.keyboard.shortcuts'
const shortcuts = ref<ShortcutConfig[]>(loadShortcuts())

export function loadShortcuts(): ShortcutConfig[] {
  try {
    const raw = window.localStorage?.getItem(storageKey)
    if (raw) {
      const saved = JSON.parse(raw) as ShortcutConfig[]
      return mergeWithDefaults(saved)
    }
  } catch {
    // Fall through to defaults
  }
  return [...defaultShortcuts]
}

function mergeWithDefaults(saved: ShortcutConfig[]): ShortcutConfig[] {
  const result: ShortcutConfig[] = []
  const savedMap = new Map(saved.map(s => [s.action, s]))

  for (const defaultShortcut of defaultShortcuts) {
    const savedShortcut = savedMap.get(defaultShortcut.action)
    if (savedShortcut) {
      result.push({ ...defaultShortcut, ...savedShortcut })
    } else {
      result.push({ ...defaultShortcut })
    }
  }

  return result
}

function saveShortcuts() {
  window.localStorage?.setItem(storageKey, JSON.stringify(shortcuts.value))
}

export function updateShortcut(action: ShortcutAction, config: Partial<ShortcutConfig>) {
  const index = shortcuts.value.findIndex(s => s.action === action)
  if (index !== -1) {
    shortcuts.value[index] = { ...shortcuts.value[index], ...config }
    saveShortcuts()
  }
}

export function resetShortcut(action: ShortcutAction) {
  const defaultConfig = defaultShortcuts.find(s => s.action === action)
  if (defaultConfig) {
    updateShortcut(action, { ...defaultConfig })
  }
}

export function resetAllShortcuts() {
  shortcuts.value = [...defaultShortcuts]
  saveShortcuts()
}

export function getShortcut(action: ShortcutAction): ShortcutConfig | undefined {
  return shortcuts.value.find(s => s.action === action && s.enabled)
}

export function getAllShortcuts(): ShortcutConfig[] {
  return [...shortcuts.value]
}

export function getDefaultShortcut(action: ShortcutAction): ShortcutConfig | undefined {
  return defaultShortcuts.find(s => s.action === action)
}

export function matchShortcut(event: KeyboardEvent, action: ShortcutAction): boolean {
  const shortcut = getShortcut(action)
  if (!shortcut || !shortcut.enabled) return false

  const keyMatch = event.key.toLowerCase() === shortcut.key.toLowerCase()
  const ctrlMatch = event.ctrlKey === shortcut.ctrlKey
  const shiftMatch = event.shiftKey === shortcut.shiftKey
  const altMatch = event.altKey === shortcut.altKey
  const metaMatch = event.metaKey === shortcut.metaKey

  return keyMatch && ctrlMatch && shiftMatch && altMatch && metaMatch
}

export function formatShortcut(shortcut: ShortcutConfig): string {
  const parts: string[] = []
  if (shortcut.ctrlKey) parts.push('Ctrl')
  if (shortcut.altKey) parts.push('Alt')
  if (shortcut.shiftKey) parts.push('Shift')
  if (shortcut.metaKey) parts.push('Cmd')
  parts.push(shortcut.key)
  return parts.join(' + ')
}

export function getShortcutsByGroup(): Record<string, ShortcutConfig[]> {
  const result: Record<string, ShortcutConfig[]> = {}
  for (const group of shortcutGroups) {
    result[group.label] = group.actions
      .map(action => shortcuts.value.find(s => s.action === action))
      .filter(Boolean) as ShortcutConfig[]
  }
  return result
}

export { shortcuts }
