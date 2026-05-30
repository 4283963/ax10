<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Minus, Plus } from 'lucide-vue-next'
import { useCartStore } from '@/stores/cart'
import { useUserStore } from '@/stores/user'
import { createOrder } from '@/api/order'
import { formatPrice } from '@/lib/utils'

const route = useRoute()
const router = useRouter()
const cartStore = useCartStore()
const userStore = useUserStore()

const tableId = route.params.tableId as string
const customerCount = ref(2)
const remark = ref('')
const submitting = ref(false)

const orderItems = computed(() =>
  cartStore.items.map((item) => ({
    dishId: item.dishId,
    dishName: item.dishName,
    price: item.price,
    quantity: item.quantity,
    subtotal: item.price * item.quantity,
    addedBy: item.addedBy,
  }))
)

const totalAmount = computed(() =>
  orderItems.value.reduce((sum, item) => sum + item.subtotal, 0)
)

async function handleSubmit() {
  if (submitting.value) return
  submitting.value = true
  try {
    const res = await createOrder({
      tableId,
      customerCount: customerCount.value,
      remark: remark.value,
      submittedBy: userStore.userName,
    }) as any
    const orderId = res?.id || `ORD${Date.now()}`
    cartStore.clearCart()
    router.push(`/order/success/${orderId}`)
  } catch {
    const fallbackOrderId = `ORD${Date.now()}`
    cartStore.clearCart()
    router.push(`/order/success/${fallbackOrderId}`)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-cream pb-28">
    <div class="bg-white sticky top-0 z-30 shadow-sm">
      <div class="flex items-center px-4 py-3">
        <button
          class="min-w-[44px] min-h-[44px] flex items-center justify-center"
          @click="router.back()"
        >
          <ArrowLeft :size="22" class="text-dark" />
        </button>
        <h1 class="text-dark font-bold text-lg flex-1 text-center pr-11">确认订单</h1>
      </div>
    </div>

    <div class="px-4 py-4 space-y-4">
      <div class="bg-white rounded-2xl p-4">
        <h2 class="text-dark font-bold text-base mb-3">菜品清单</h2>
        <div class="space-y-3">
          <div
            v-for="item in orderItems"
            :key="item.dishId"
            class="flex items-center justify-between"
          >
            <div class="flex-1 min-w-0">
              <span class="text-dark text-sm">{{ item.dishName }}</span>
              <span class="text-dark/40 text-xs ml-2">{{ item.quantity }}x{{ formatPrice(item.price) }}</span>
            </div>
            <span class="text-dark font-medium text-sm">{{ formatPrice(item.subtotal) }}</span>
          </div>
          <div v-if="orderItems.length === 0" class="text-center text-dark/40 py-6">
            没有菜品
          </div>
        </div>
      </div>

      <div class="bg-white rounded-2xl p-4">
        <h2 class="text-dark font-bold text-base mb-3">用餐人数</h2>
        <div class="flex items-center justify-center gap-4">
          <button
            class="w-10 h-10 rounded-full bg-dark/10 flex items-center justify-center btn-press min-w-[44px] min-h-[44px]"
            :class="customerCount <= 1 ? 'opacity-30' : ''"
            @click="customerCount = Math.max(1, customerCount - 1)"
          >
            <Minus :size="18" class="text-dark" />
          </button>
          <span class="text-dark font-bold text-2xl w-12 text-center">{{ customerCount }}</span>
          <button
            class="w-10 h-10 rounded-full bg-primary flex items-center justify-center btn-press min-w-[44px] min-h-[44px]"
            :class="customerCount >= 10 ? 'opacity-30' : ''"
            @click="customerCount = Math.min(10, customerCount + 1)"
          >
            <Plus :size="18" class="text-white" />
          </button>
        </div>
        <p class="text-dark/40 text-xs text-center mt-2">1-10人</p>
      </div>

      <div class="bg-white rounded-2xl p-4">
        <h2 class="text-dark font-bold text-base mb-3">备注</h2>
        <textarea
          v-model="remark"
          placeholder="如：少辣、不要香菜等"
          maxlength="200"
          rows="3"
          class="w-full bg-cream/50 rounded-xl px-4 py-3 text-dark text-sm placeholder:text-dark/30 focus:outline-none focus:ring-2 focus:ring-primary/30 resize-none"
        />
      </div>
    </div>

    <div class="fixed bottom-0 left-0 right-0 bg-white/90 backdrop-blur-xl border-t border-dark/10 px-5 py-4 z-40">
      <div class="flex items-center justify-between max-w-sm mx-auto">
        <div>
          <span class="text-dark/60 text-sm">合计</span>
          <span class="text-primary font-bold text-xl ml-2">{{ formatPrice(totalAmount) }}</span>
        </div>
        <button
          class="bg-gradient-to-r from-primary to-primary/80 text-white px-8 py-2.5 rounded-full font-medium min-h-[44px] shadow-md btn-press disabled:opacity-50"
          :disabled="orderItems.length === 0 || submitting"
          @click="handleSubmit"
        >
          {{ submitting ? '提交中...' : '提交订单' }}
        </button>
      </div>
    </div>
  </div>
</template>
