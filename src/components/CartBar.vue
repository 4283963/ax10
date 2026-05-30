<script setup lang="ts">
import { ShoppingCart } from 'lucide-vue-next'
import { useCart } from '@/composables/useCart'
import { formatPrice } from '@/lib/utils'

defineProps<{
  onClick: () => void
}>()

const { totalCount, totalAmount } = useCart()
</script>

<template>
  <div
    v-if="totalCount > 0"
    class="fixed bottom-0 left-0 right-0 z-40 px-4 pb-4"
  >
    <div
      class="bg-dark/80 backdrop-blur-xl rounded-2xl px-5 py-3 flex items-center justify-between shadow-lg cursor-pointer min-h-[56px]"
      @click="onClick"
    >
      <div class="flex items-center gap-3">
        <div class="relative">
          <ShoppingCart :size="24" class="text-white" />
          <span
            class="absolute -top-2 -right-2 bg-primary text-white text-xs rounded-full w-5 h-5 flex items-center justify-center font-medium"
          >
            {{ totalCount > 99 ? '99+' : totalCount }}
          </span>
        </div>
        <span class="text-white font-bold text-lg">{{ formatPrice(totalAmount) }}</span>
      </div>
      <button class="bg-primary text-white px-6 py-2 rounded-full font-medium text-sm min-h-[44px]">
        去结算
      </button>
    </div>
  </div>
</template>
