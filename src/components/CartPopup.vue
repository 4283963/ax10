<script setup lang="ts">
import { X, Trash2 } from 'lucide-vue-next'
import CartItem from './CartItem.vue'
import { useCart } from '@/composables/useCart'
import { formatPrice } from '@/lib/utils'

defineProps<{
  visible: boolean
  onClose: () => void
  onCheckout: () => void
}>()

const { items, totalAmount, clearAll } = useCart()
</script>

<template>
  <Teleport to="body">
    <Transition name="fade">
      <div
        v-if="visible"
        class="fixed inset-0 z-50 bg-black/40"
        @click.self="onClose"
      />
    </Transition>
    <Transition name="slide-up">
      <div
        v-if="visible"
        class="fixed bottom-0 left-0 right-0 z-50 bg-cream rounded-t-3xl max-h-[50vh] flex flex-col"
      >
        <div class="flex items-center justify-between px-5 py-4 border-b border-dark/10">
          <h3 class="text-dark font-bold text-lg">购物车</h3>
          <div class="flex items-center gap-3">
            <button
              class="text-dark/40 text-sm flex items-center gap-1 min-h-[44px] min-w-[44px] justify-center"
              @click="clearAll"
            >
              <Trash2 :size="14" />
              <span>清空</span>
            </button>
            <button
              class="text-dark/40 min-h-[44px] min-w-[44px] flex items-center justify-center"
              @click="onClose"
            >
              <X :size="20" />
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-y-auto px-5 py-3">
          <CartItem
            v-for="item in items"
            :key="item.dishId"
            :item="item"
          />
          <div v-if="items.length === 0" class="text-center text-dark/40 py-10">
            购物车是空的
          </div>
        </div>
        <div class="px-5 py-4 border-t border-dark/10 flex items-center justify-between bg-white/50">
          <span class="text-dark/60">合计</span>
          <div class="flex items-center gap-3">
            <span class="text-primary font-bold text-xl">{{ formatPrice(totalAmount) }}</span>
            <button
              class="bg-primary text-white px-8 py-2.5 rounded-full font-medium min-h-[44px]"
              @click="onCheckout"
            >
              去结算
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
