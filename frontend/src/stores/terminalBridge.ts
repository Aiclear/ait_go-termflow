import { getBroadcastTargets, isSessionBroadcastEnabled } from './broadcastGroups'

type TerminalWriter = (command: string, execute: boolean) => void

const writers = new Map<string, TerminalWriter>()

let broadcastingSessionId: string | null = null

export function registerTerminalWriter(sessionId: string, writer: TerminalWriter) {
  writers.set(sessionId, writer)

  return () => {
    if (writers.get(sessionId) === writer) {
      writers.delete(sessionId)
    }
  }
}

export function sendCommandToSession(sessionId: string | null | undefined, command: string, execute = true) {
  if (!sessionId) return false

  const writer = writers.get(sessionId)
  if (!writer) return false

  writer(command, execute)

  const targets = getBroadcastTargets(sessionId)
  for (const targetId of targets) {
    const targetWriter = writers.get(targetId)
    if (targetWriter) {
      targetWriter(command, execute)
    }
  }

  return true
}

export function sendRawInputToSession(sessionId: string, input: string) {
  const writer = writers.get(sessionId)
  if (!writer) return false

  if (broadcastingSessionId === sessionId) {
    return false
  }

  try {
    broadcastingSessionId = sessionId

    writer(input, false)

    const targets = getBroadcastTargets(sessionId)
    for (const targetId of targets) {
      const targetWriter = writers.get(targetId)
      if (targetWriter) {
        targetWriter(input, false)
      }
    }
  } finally {
    broadcastingSessionId = null
  }

  return true
}

export function hasTerminalWriter(sessionId: string): boolean {
  return writers.has(sessionId)
}
