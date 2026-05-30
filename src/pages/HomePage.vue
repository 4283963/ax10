<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { UtensilsCrossed } from 'lucide-vue-next'

const router = useRouter()
const tableId = ref('')

const quickTables = ['A01', 'A02', 'B01', 'B02']

function goToScan(id: string) {
  if (!id.trim()) return
  router.push(`/scan/${id.trim()}`)
}
</script>

<template>
  <div class="min-h-screen bg-cream flex items-center justify-center p-6">
    <div class="w-full max-w-sm">
      <div class="bg-white rounded-3xl shadow-lg p-8 text-center">
        <div class="w-20 h-20 bg-gradient-to-br from-primary to-secondary rounded-2xl flex items-center justify-center mx-auto mb-5">
          <UtensilsCrossed :size="40" class="text-white" />
        </div>
        <h1 class="text-dark text-2xl font-bold mb-2">多人同桌点餐</h1>
        <p class="text-dark/50 text-sm mb-8">扫码或输入桌号，与好友一起点餐</p>

        <div class="mb-6">
          <input
            v-model="tableId"
            type="text"
            placeholder="请输入桌号"
            class="w-full h-12 px-4 rounded-2xl border-2 border-dark/10 bg-cream/50 text-center text-lg font-medium text-dark placeholder:text-dark/30 focus:outline-none focus:border-primary transition-colors"
            @keyup.enter="goToScan(tableId)"
          />
        </div>

        <div class="grid grid-cols-2 gap-3 mb-6">
          <button
            v-for="t in quickTables"
            :key="t"
            class="h-12 rounded-2xl border-2 border-primary/20 text-primary font-medium hover:bg-primary/5 transition-colors btn-press"
            @click="goToScan(t)"
          >
            {{ t }}
          </button>
        </div>

        <button
          class="w-full h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium text-base shadow-md hover:shadow-lg transition-shadow btn-press disabled:opacity-50"
          :disabled="!tableId.trim()"
          @click="goToScan(tableId)"
        >
          进入点餐
        </button>
      </div>
    </div>
  </div>
</template>
