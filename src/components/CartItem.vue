<script setup lang="ts">
import { Plus, Minus } from 'lucide-vue-next'
import type { CartItem as CartItemType } from '@/types'
import { useCart } from '@/composables/useCart'
import { formatPrice } from '@/lib/utils'

defineProps<{
  item: CartItemType
}>()

const { updateQuantity, removeItem } = useCart()

function handleDecrease(dishId: number, quantity: number) {
  if (quantity <= 1) {
    removeItem(dishId)
  } else {
    updateQuantity(dishId, quantity - 1)
  }
}
</script>

<template>
  <div class="flex items-center gap-3 py-3 border-b border-dark/5 last:border-b-0">
    <div class="flex-1 min-w-0">
      <div class="flex items-center gap-2">
        <span class="text-dark font-medium text-sm truncate">{{ item.dishName }}</span>
        <span class="bg-secondary/20 text-secondary text-xs px-2 py-0.5 rounded-full flex-shrink-0">
          {{ item.addedBy }}
        </span>
      </div>
      <span class="text-primary text-sm font-medium">{{ formatPrice(item.price) }}</span>
    </div>
    <div class="flex items-center gap-2 flex-shrink-0">
      <button
        class="w-7 h-7 rounded-full bg-dark/10 flex items-center justify-center btn-press min-w-[44px] min-h-[44px]"
        @click="handleDecrease(item.dishId, item.quantity)"
      >
        <Minus :size="14" class="text-dark/60" />
      </button>
      <span class="text-dark font-medium w-6 text-center text-sm">{{ item.quantity }}</span>
      <button
        class="w-7 h-7 rounded-full bg-primary flex items-center justify-center btn-press min-w-[44px] min-h-[44px]"
        @click="updateQuantity(item.dishId, item.quantity + 1)"
      >
        <Plus :size="14" class="text-white" />
      </button>
    </div>
  </div>
</template>
