import { ref, computed } from 'vue'
import { sessions } from './sessions'

export interface BroadcastGroup {
  id: string
  name: string
  color: string
  sessionIds: string[]
}

const groupColors = [
  '#E74C3C',
  '#3498DB',
  '#2ECC71',
  '#F39C12',
  '#9B59B6',
  '#1ABC9C',
  '#E67E22',
  '#34495E',
]

let groupCounter = 0

function generateGroupId(): string {
  return `group-${++groupCounter}`
}

function getNextColor(): string {
  return groupColors[groupCounter % groupColors.length]
}

export const broadcastGroups = ref<BroadcastGroup[]>([])

export const activeGroupId = ref<string | null>(null)

export const groupsBySession = computed(() => {
  const map = new Map<string, BroadcastGroup>()
  for (const group of broadcastGroups.value) {
    for (const sessionId of group.sessionIds) {
      map.set(sessionId, group)
    }
  }
  return map
})

export const sessionsWithBroadcastEnabled = ref<Set<string>>(new Set())

export function isSessionBroadcastEnabled(sessionId: string): boolean {
  return sessionsWithBroadcastEnabled.value.has(sessionId)
}

export function toggleSessionBroadcast(sessionId: string): boolean {
  if (sessionsWithBroadcastEnabled.value.has(sessionId)) {
    sessionsWithBroadcastEnabled.value.delete(sessionId)
    return false
  } else {
    sessionsWithBroadcastEnabled.value.add(sessionId)
    return true
  }
}

export function getGroupForSession(sessionId: string): BroadcastGroup | undefined {
  return groupsBySession.value.get(sessionId)
}

export function getGroupMembers(sessionId: string): string[] {
  const group = getGroupForSession(sessionId)
  if (!group) return []
  return group.sessionIds.filter(id => {
    const session = sessions.value.find(s => s.id === id)
    return session?.connected ?? false
  })
}

export function getBroadcastTargets(sessionId: string): string[] {
  const members = getGroupMembers(sessionId)
  return members.filter(id => id !== sessionId && isSessionBroadcastEnabled(id))
}

export function createGroup(name: string): BroadcastGroup {
  const group: BroadcastGroup = {
    id: generateGroupId(),
    name: name || `Group ${groupCounter}`,
    color: getNextColor(),
    sessionIds: [],
  }
  broadcastGroups.value.push(group)
  activeGroupId.value = group.id
  return group
}

export function deleteGroup(groupId: string): void {
  const index = broadcastGroups.value.findIndex(g => g.id === groupId)
  if (index === -1) return

  const group = broadcastGroups.value[index]
  for (const sessionId of group.sessionIds) {
    sessionsWithBroadcastEnabled.value.delete(sessionId)
  }

  broadcastGroups.value.splice(index, 1)

  if (activeGroupId.value === groupId) {
    activeGroupId.value = broadcastGroups.value[0]?.id ?? null
  }
}

export function renameGroup(groupId: string, name: string): boolean {
  const group = broadcastGroups.value.find(g => g.id === groupId)
  if (!group) return false
  group.name = name || `Group ${groupCounter}`
  return true
}

export function addSessionToGroup(sessionId: string, groupId: string): boolean {
  const group = broadcastGroups.value.find(g => g.id === groupId)
  if (!group) return false

  for (const g of broadcastGroups.value) {
    const idx = g.sessionIds.indexOf(sessionId)
    if (idx !== -1) {
      g.sessionIds.splice(idx, 1)
    }
  }

  if (!group.sessionIds.includes(sessionId)) {
    group.sessionIds.push(sessionId)
  }

  sessionsWithBroadcastEnabled.value.add(sessionId)

  return true
}

export function removeSessionFromGroup(sessionId: string): boolean {
  for (const group of broadcastGroups.value) {
    const idx = group.sessionIds.indexOf(sessionId)
    if (idx !== -1) {
      group.sessionIds.splice(idx, 1)
      sessionsWithBroadcastEnabled.value.delete(sessionId)
      if (group.sessionIds.length === 0) {
        const groupIdx = broadcastGroups.value.indexOf(group)
        if (groupIdx !== -1) {
          broadcastGroups.value.splice(groupIdx, 1)
          if (activeGroupId.value === group.id) {
            activeGroupId.value = broadcastGroups.value[0]?.id ?? null
          }
        }
      }
      return true
    }
  }
  return false
}

export function cleanupGroupForClosedSession(sessionId: string): void {
  removeSessionFromGroup(sessionId)
}
