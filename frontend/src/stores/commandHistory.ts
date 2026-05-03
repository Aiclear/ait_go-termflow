import { computed, ref } from 'vue'

export interface CommandHistoryItem {
  id: number
  command: string
  connectionId: number
  hostKey: string
  executedAt: string
  lastUsedAt: string
  useCount: number
}

export interface CommandHistorySettings {
  maxHistoryItems: number
  shareAcrossHosts: boolean
  autocompleteEnabled: boolean
}

const defaultSettings: CommandHistorySettings = {
  maxHistoryItems: 200,
  shareAcrossHosts: false,
  autocompleteEnabled: true,
}

const historySettings = ref<CommandHistorySettings>({ ...defaultSettings })
const suggestions = ref<CommandHistoryItem[]>([])
const recentCommands = ref<CommandHistoryItem[]>([])
const suggestionsLoaded = ref(false)

export const isAutocompleteEnabled = computed(() => historySettings.value.autocompleteEnabled)

let settingsLoaded = false

export async function loadHistorySettings(): Promise<CommandHistorySettings> {
  if (settingsLoaded) {
    return historySettings.value
  }
  try {
    const { HistoryGetSettings } = await import('../../wailsjs/go/main/App')
    const result = await HistoryGetSettings()
    if (result) {
      historySettings.value = {
        maxHistoryItems: result.maxHistoryItems ?? defaultSettings.maxHistoryItems,
        shareAcrossHosts: result.shareAcrossHosts ?? defaultSettings.shareAcrossHosts,
        autocompleteEnabled: result.autocompleteEnabled ?? defaultSettings.autocompleteEnabled,
      }
    }
    settingsLoaded = true
  } catch (e) {
    console.warn('loadHistorySettings failed (dev mode?):', e)
    historySettings.value = { ...defaultSettings }
    settingsLoaded = true
  }
  return historySettings.value
}

export async function saveHistorySettings(settings: Partial<CommandHistorySettings>): Promise<void> {
  const newSettings = { ...historySettings.value, ...settings }
  try {
    const { HistorySaveSettings } = await import('../../wailsjs/go/main/App')
    await HistorySaveSettings(newSettings)
    historySettings.value = newSettings
  } catch (e) {
    console.warn('saveHistorySettings failed:', e)
    historySettings.value = newSettings
  }
}

export async function recordCommand(sessionId: string, command: string): Promise<void> {
  if (!command || command.trim().length < 2) {
    return
  }
  try {
    const { HistoryRecordCommand } = await import('../../wailsjs/go/main/App')
    await HistoryRecordCommand(sessionId, command.trim())
  } catch (e) {
    console.warn('recordCommand failed:', e)
  }
}

export async function getSuggestions(
  sessionId: string,
  prefix: string,
  limit: number = 10
): Promise<CommandHistoryItem[]> {
  if (!prefix || prefix.trim().length === 0) {
    suggestions.value = []
    return []
  }
  try {
    const { HistoryGetSuggestions } = await import('../../wailsjs/go/main/App')
    const result = await HistoryGetSuggestions(sessionId, prefix.trim(), limit)
    suggestions.value = result ?? []
    suggestionsLoaded.value = true
    return suggestions.value
  } catch (e) {
    console.warn('getSuggestions failed (dev mode?):', e)
    suggestions.value = getMockSuggestions(prefix)
    return suggestions.value
  }
}

export async function getRecentCommands(
  sessionId: string,
  limit: number = 20
): Promise<CommandHistoryItem[]> {
  try {
    const { HistoryGetRecent } = await import('../../wailsjs/go/main/App')
    const result = await HistoryGetRecent(sessionId, limit)
    recentCommands.value = result ?? []
    return recentCommands.value
  } catch (e) {
    console.warn('getRecentCommands failed (dev mode?):', e)
    recentCommands.value = getMockRecentCommands()
    return recentCommands.value
  }
}

export async function clearHistory(sessionId: string): Promise<void> {
  try {
    const { HistoryClear } = await import('../../wailsjs/go/main/App')
    await HistoryClear(sessionId)
    recentCommands.value = []
    suggestions.value = []
  } catch (e) {
    console.warn('clearHistory failed:', e)
  }
}

function getMockSuggestions(prefix: string): CommandHistoryItem[] {
  const mockCommands = [
    'ls -la',
    'cd /var/log',
    'tail -f /var/log/nginx/access.log',
    'grep -r "error" /var/log',
    'docker ps',
    'docker logs -f nginx',
    'systemctl status nginx',
    'systemctl restart nginx',
    'df -h',
    'du -sh *',
    'top',
    'htop',
    'free -m',
    'vmstat 1',
    'netstat -tulpn',
    'ss -tulpn',
    'iptables -L',
    'ufw status',
    'cat /etc/hosts',
    'curl -I http://localhost',
    'wget http://example.com/file',
    'tar -czf backup.tar.gz /data',
    'tar -xzf backup.tar.gz',
    'zip -r archive.zip folder',
    'unzip archive.zip',
    'find . -name "*.log"',
    'find . -type f -size +100M',
    'chmod 755 script.sh',
    'chown -R user:group /data',
    'rsync -avz /source/ /dest/',
    'scp file.txt user@host:/path/',
    'ssh user@host',
    'git status',
    'git log --oneline -10',
    'git diff',
    'git add .',
    'git commit -m "update"',
    'git pull origin main',
    'git push origin main',
    'npm install',
    'npm run build',
    'npm start',
    'yarn install',
    'yarn build',
    'pip install -r requirements.txt',
    'python app.py',
    'go run main.go',
    'go build',
    'cargo run',
    'cargo build',
  ]

  const lowerPrefix = prefix.toLowerCase()
  return mockCommands
    .filter(cmd => cmd.toLowerCase().startsWith(lowerPrefix))
    .slice(0, 10)
    .map((cmd, idx) => ({
      id: idx + 1,
      command: cmd,
      connectionId: 1,
      hostKey: 'dev@localhost:22',
      executedAt: new Date().toISOString(),
      lastUsedAt: new Date().toISOString(),
      useCount: Math.floor(Math.random() * 10) + 1,
    }))
}

function getMockRecentCommands(): CommandHistoryItem[] {
  const mockCommands = [
    'ls -la',
    'cd /var/log',
    'tail -f /var/log/nginx/access.log',
    'grep -r "error" /var/log',
    'docker ps',
    'systemctl status nginx',
    'df -h',
    'top',
    'free -m',
    'netstat -tulpn',
  ]

  return mockCommands.map((cmd, idx) => ({
    id: idx + 1,
    command: cmd,
    connectionId: 1,
    hostKey: 'dev@localhost:22',
    executedAt: new Date(Date.now() - idx * 60000).toISOString(),
    lastUsedAt: new Date(Date.now() - idx * 60000).toISOString(),
    useCount: Math.floor(Math.random() * 10) + 1,
  }))
}

export { historySettings, suggestions, recentCommands, suggestionsLoaded }
