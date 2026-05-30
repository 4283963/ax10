<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Users, ArrowRight } from 'lucide-vue-next'
import { useUserStore } from '@/stores/user'
import { useWebSocket } from '@/composables/useWebSocket'
import { generateUserId } from '@/lib/utils'
import { getTableInfo } from '@/api/table'
import type { Table } from '@/types'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { connect } = useWebSocket()

const tableId = route.params.tableId as string
const nickname = ref('')
const tableInfo = ref<Table | null>(null)

const fallbackTables: Record<string, Table> = {
  A01: { id: 't_a01', tableNo: 'A01', roomName: '大厅', seatCount: 4, status: 'idle' },
  A02: { id: 't_a02', tableNo: 'A02', roomName: '大厅', seatCount: 4, status: 'idle' },
  B01: { id: 't_b01', tableNo: 'B01', roomName: '包间1', seatCount: 6, status: 'idle' },
  B02: { id: 't_b02', tableNo: 'B02', roomName: '包间2', seatCount: 8, status: 'idle' },
}

onMounted(async () => {
  try {
    const data = await getTableInfo(tableId) as any
    tableInfo.value = data || fallbackTables[tableId] || {
      id: '0', tableNo: tableId, roomName: '大厅', seatCount: 4, status: 'idle',
    }
  } catch {
    tableInfo.value = fallbackTables[tableId] || {
      id: '0', tableNo: tableId, roomName: '大厅', seatCount: 4, status: 'idle',
    }
  }
})

function handleJoin() {
  if (!nickname.value.trim()) return

  const userId = userStore.userId || generateUserId()
  userStore.setUserId(userId)
  userStore.setUserName(nickname.value.trim())
  userStore.setTableId(tableId)

  const wsUrl = `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/ws/ordering/${tableId}/${userId}`
  connect(wsUrl)

  router.push(`/menu/${tableId}`)
}
</script>

<template>
  <div class="min-h-screen bg-cream p-6">
    <div class="max-w-sm mx-auto">
      <div class="bg-gradient-to-br from-primary to-primary/80 rounded-3xl p-8 text-white text-center shadow-lg mb-8">
        <div class="w-16 h-16 bg-white/20 rounded-2xl flex items-center justify-center mx-auto mb-4">
          <Users :size="32" class="text-white" />
        </div>
        <h1 class="text-3xl font-bold mb-1">{{ tableInfo?.tableNo || tableId }}</h1>
        <p class="text-white/80 text-sm">{{ tableInfo?.roomName || '大厅' }}</p>
        <p class="text-white/60 text-xs mt-1">{{ tableInfo?.seatCount || 4 }}人座</p>
      </div>

      <div class="bg-white rounded-3xl shadow-sm p-6">
        <h2 class="text-dark font-bold text-lg mb-4">输入你的昵称</h2>
        <input
          v-model="nickname"
          type="text"
          placeholder="大家怎么称呼你？"
          maxlength="10"
          class="w-full h-12 px-4 rounded-2xl border-2 border-dark/10 bg-cream/50 text-dark placeholder:text-dark/30 focus:outline-none focus:border-primary transition-colors mb-5"
          @keyup.enter="handleJoin"
        />
        <button
          class="w-full h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium text-base flex items-center justify-center gap-2 shadow-md btn-press disabled:opacity-50"
          :disabled="!nickname.trim()"
          @click="handleJoin"
        >
          <span>加入点餐</span>
          <ArrowRight :size="18" />
        </button>
      </div>
    </div>
  </div>
</template>
