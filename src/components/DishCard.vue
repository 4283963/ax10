<script setup lang="ts">
import { computed } from 'vue'
import { Plus, Minus } from 'lucide-vue-next'
import type { Dish } from '@/types'
import { useCart } from '@/composables/useCart'
import { formatPrice, getCategoryGradient } from '@/lib/utils'

const props = defineProps<{
  dish: Dish
  categoryName: string
}>()

const { addItem, updateQuantity, getItemQuantity } = useCart()

const quantity = computed(() => getItemQuantity(props.dish.id))

function handleAdd() {
  if (quantity.value === 0) {
    addItem({ id: props.dish.id, name: props.dish.name, price: props.dish.price })
  } else {
    updateQuantity(props.dish.id, quantity.value + 1)
  }
}

function handleDecrease() {
  if (quantity.value > 0) {
    updateQuantity(props.dish.id, quantity.value - 1)
  }
}
</script>

<template>
  <div class="flex gap-3 bg-white rounded-2xl p-3 shadow-sm">
    <div
      class="w-24 h-24 rounded-xl flex-shrink-0 bg-gradient-to-br flex items-center justify-center"
      :class="getCategoryGradient(categoryName)"
    >
      <span class="text-white/80 text-2xl font-bold">{{ dish.name.charAt(0) }}</span>
    </div>
    <div class="flex-1 min-w-0 flex flex-col justify-between">
      <div>
        <h3 class="text-dark font-medium text-base truncate">{{ dish.name }}</h3>
        <p class="text-dark/50 text-xs mt-0.5 line-clamp-2">{{ dish.description }}</p>
        <div class="flex items-center gap-2 mt-1">
          <span class="text-primary font-bold text-base">{{ formatPrice(dish.price) }}</span>
          <span class="text-dark/40 text-xs">月售{{ dish.sales }}</span>
        </div>
      </div>
      <div class="flex items-center justify-end gap-1">
        <button
          v-if="quantity > 0"
          class="w-8 h-8 rounded-full bg-dark/10 flex items-center justify-center btn-press relative"
          @click="handleDecrease"
        >
          <span class="absolute inset-0 -m-2"></span>
          <Minus :size="14" class="text-dark/60" />
        </button>
        <span v-if="quantity > 0" class="text-dark font-medium w-6 text-center text-sm">{{ quantity }}</span>
        <button
          class="w-8 h-8 rounded-full bg-primary flex items-center justify-center btn-press relative"
          @click="handleAdd"
        >
          <span class="absolute inset-0 -m-2"></span>
          <Plus :size="14" class="text-white" />
        </button>
      </div>
    </div>
  </div>
</template>
