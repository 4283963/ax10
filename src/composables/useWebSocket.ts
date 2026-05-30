import { ref, onUnmounted } from 'vue'
import type { WsMessage } from '@/types'
import { useUserStore } from '@/stores/user'

export function useWebSocket() {
  const ws = ref<WebSocket | null>(null)
  const isConnected = ref(false)
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null
  let messageCallback: ((msg: WsMessage) => void) | null = null
  const userStore = useUserStore()

  function startHeartbeat() {
    stopHeartbeat()
    heartbeatTimer = setInterval(() => {
      if (ws.value && ws.value.readyState === WebSocket.OPEN) {
        ws.value.send(JSON.stringify({ type: 'ping' }))
      }
    }, 30000)
  }

  function stopHeartbeat() {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  function sendUserName() {
    if (ws.value && ws.value.readyState === WebSocket.OPEN && userStore.userName) {
      ws.value.send(JSON.stringify({
        type: 'set_user_name',
        data: userStore.userName,
      }))
    }
  }

  function connect(url: string) {
    disconnect()

    ws.value = new WebSocket(url)

    ws.value.onopen = () => {
      isConnected.value = true
      startHeartbeat()
      sendUserName()
    }

    ws.value.onclose = () => {
      isConnected.value = false
      stopHeartbeat()
      reconnectTimer = setTimeout(() => {
        connect(url)
      }, 3000)
    }

    ws.value.onerror = () => {
      isConnected.value = false
    }

    ws.value.onmessage = (event) => {
      try {
        const msg: WsMessage = JSON.parse(event.data)
        if (msg.type === 'pong') return
        if (msg.type === 'ping') {
          ws.value?.send(JSON.stringify({ type: 'pong' }))
          return
        }
        messageCallback?.(msg)
      } catch {
        console.error('Failed to parse WebSocket message')
      }
    }
  }

  function disconnect() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    stopHeartbeat()
    if (ws.value) {
      ws.value.onclose = null
      ws.value.close()
      ws.value = null
    }
    isConnected.value = false
  }

  function send(data: any) {
    if (ws.value && ws.value.readyState === WebSocket.OPEN) {
      ws.value.send(JSON.stringify(data))
    }
  }

  function onMessage(callback: (msg: WsMessage) => void) {
    messageCallback = callback
  }

  onUnmounted(() => {
    disconnect()
  })

  return {
    isConnected,
    connect,
    disconnect,
    send,
    onMessage,
  }
}
