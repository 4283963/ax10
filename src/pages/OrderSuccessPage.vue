<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { CheckCircle, Home, Users, CreditCard, Clock, UserCheck } from 'lucide-vue-next'
import { getOrder } from '@/api/order'
import { splitBill, getPaymentsByOrder } from '@/api/payment'
import { useWebSocket } from '@/composables/useWebSocket'
import { useUserStore } from '@/stores/user'
import { formatPrice } from '@/lib/utils'
import type { Order, Payment, WsMessage } from '@/types'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { onMessage, connect, disconnect } = useWebSocket()

const orderId = route.params.orderId as string
const order = ref<Order | null>(null)
const orderTime = ref('')
const tableNo = ref('')
const totalAmount = ref(0)
const items = ref<{ dishName: string; quantity: number; subtotal: number }[]>([])
const payments = ref<Payment[]>([])
const splitting = ref(false)
const splitError = ref('')
const showSplitConfirm = ref(false)

const paidCount = computed(() => payments.value.filter((p) => p.status === 'paid').length)
const totalPersons = computed(() => payments.value.length || 1)
const allPaid = computed(() => paidCount.value > 0 && paidCount.value === totalPersons.value)
const isSplitPaying = computed(() => order.value?.status === 'split_paying')
const isCompleted = computed(() => order.value?.status === 'completed' || order.value?.status === 'paid')

onMounted(async () => {
  try {
    const data = await getOrder(orderId) as any
    const o = data?.id ? data : null
    if (o) {
      order.value = o
      tableNo.value = o.tableNo || o.tableId || ''
      totalAmount.value = o.totalAmount || 0
      items.value = (o.items || []).map((i: any) => ({
        dishName: i.dishName,
        quantity: i.quantity,
        subtotal: i.subtotal,
      }))
      orderTime.value = o.createdAt || ''

      if (o.status === 'split_paying') {
        loadPayments()
      }
    }
  } catch {
    tableNo.value = ''
  }

  if (!orderTime.value) {
    const now = new Date()
    orderTime.value = `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}-${String(now.getDate()).padStart(2, '0')} ${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}:${String(now.getSeconds()).padStart(2, '0')}`
  }

  if (userStore.tableId && userStore.userId) {
    const wsUrl = `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/ws/ordering/${userStore.tableId}/${userStore.userId}`
    connect(wsUrl)
  }

  onMessage((msg: WsMessage) => {
    if (msg.type === 'split_pay_request') {
      if (msg.data?.orderId === orderId) {
        if (order.value) {
          order.value.status = 'split_paying'
        }
        loadPayments()
      }
    }
    if (msg.type === 'payment_success' || msg.type === 'order_status_updated') {
      if (msg.data?.orderId === orderId) {
        loadPayments()
        if (msg.data.status) {
          if (order.value) {
            order.value.status = msg.data.status
          }
        }
      }
    }
  })
})

onUnmounted(() => {
  disconnect()
})

async function loadPayments() {
  try {
    const data = await getPaymentsByOrder(orderId) as any
    if (data?.payments) {
      payments.value = data.payments
      if (order.value && data.allPaid) {
        order.value.status = 'completed'
      }
    }
  } catch {
    console.error('load payments failed')
  }
}

function requestSplitBill() {
  showSplitConfirm.value = true
}

async function confirmSplitBill() {
  if (splitting.value) return
  splitting.value = true
  splitError.value = ''
  showSplitConfirm.value = false

  try {
    await splitBill(userStore.tableId, {
      orderId,
      userId: userStore.userId,
    })
    if (order.value) {
      order.value.status = 'split_paying'
    }
    loadPayments()
  } catch (err: any) {
    splitError.value = err.message || '发起分摊失败，请重试'
  } finally {
    splitting.value = false
  }
}

function goPay(paymentId: string) {
  router.push(`/pay/${paymentId}`)
}

function getMyPayment(): Payment | undefined {
  return payments.value.find((p) => p.userId === userStore.userId)
}
</script>

<template>
  <div class="min-h-screen bg-cream p-6">
    <div class="max-w-sm mx-auto">
      <div class="text-center py-10">
        <div class="w-20 h-20 bg-green-500/10 rounded-full flex items-center justify-center mx-auto mb-5">
          <CheckCircle :size="48" class="text-green-500" />
        </div>
        <h1 class="text-dark text-2xl font-bold mb-2">下单成功！</h1>
        <p v-if="isCompleted" class="text-green-600 text-sm">订单已完成</p>
        <p v-else-if="isSplitPaying" class="text-primary text-sm">AA 分摊中，等待全员支付</p>
        <p v-else class="text-dark/50 text-sm">请耐心等待上菜</p>
      </div>

      <div class="bg-white rounded-2xl p-5 space-y-3 mb-6">
        <div class="flex justify-between text-sm">
          <span class="text-dark/50">订单号</span>
          <span class="text-dark font-medium">{{ orderId }}</span>
        </div>
        <div v-if="tableNo" class="flex justify-between text-sm">
          <span class="text-dark/50">桌号</span>
          <span class="text-dark font-medium">{{ tableNo }}</span>
        </div>
        <div class="flex justify-between text-sm">
          <span class="text-dark/50">下单时间</span>
          <span class="text-dark font-medium">{{ orderTime }}</span>
        </div>
        <div v-if="isSplitPaying" class="flex justify-between text-sm pt-3 border-t border-dark/10">
          <span class="text-dark/50 flex items-center gap-1">
            <Users :size="14" />
            支付进度
          </span>
          <span class="text-primary font-medium">{{ paidCount }}/{{ totalPersons }} 人已支付</span>
        </div>
      </div>

      <div v-if="items.length > 0" class="bg-white rounded-2xl p-5 mb-6">
        <h2 class="text-dark font-bold text-base mb-3">菜品清单</h2>
        <div class="space-y-2">
          <div
            v-for="item in items"
            :key="item.dishName"
            class="flex justify-between text-sm"
          >
            <span class="text-dark">{{ item.dishName }} x{{ item.quantity }}</span>
            <span class="text-dark font-medium">{{ formatPrice(item.subtotal) }}</span>
          </div>
          <div class="border-t border-dark/10 pt-2 mt-2 flex justify-between">
            <span class="text-dark font-medium text-sm">合计</span>
            <span class="text-primary font-bold">{{ formatPrice(totalAmount) }}</span>
          </div>
        </div>
      </div>

      <div v-if="isSplitPaying && payments.length > 0" class="bg-white rounded-2xl p-5 mb-6">
        <h2 class="text-dark font-bold text-base mb-4 flex items-center gap-2">
          <Users :size="16" class="text-primary" />
          分摊明细
        </h2>
        <div class="space-y-3">
          <div
            v-for="payment in payments"
            :key="payment.id"
            class="flex items-center justify-between p-3 rounded-xl"
            :class="payment.status === 'paid' ? 'bg-green-50' : 'bg-cream/50'"
          >
            <div class="flex items-center gap-3">
              <div
                class="w-8 h-8 rounded-full flex items-center justify-center"
                :class="payment.status === 'paid' ? 'bg-green-500/20' : 'bg-dark/10'"
              >
                <UserCheck v-if="payment.status === 'paid'" :size="16" class="text-green-600" />
                <Clock v-else :size="16" class="text-dark/40" />
              </div>
              <div>
                <p class="text-dark font-medium text-sm">{{ payment.userName }}</p>
                <p class="text-dark/50 text-xs">
                  {{ payment.status === 'paid' ? '已支付' : '待支付' }}
                </p>
              </div>
            </div>
            <div class="text-right">
              <p class="text-dark font-bold text-sm">{{ formatPrice(payment.amount) }}</p>
              <button
                v-if="payment.userId === userStore.userId && payment.status !== 'paid'"
                class="text-primary text-xs font-medium mt-1"
                @click="goPay(payment.id)"
              >
                去支付 →
              </button>
            </div>
          </div>
        </div>
      </div>

      <div v-if="!isSplitPaying && !isCompleted" class="mb-6">
        <button
          class="w-full h-12 bg-gradient-to-r from-secondary to-secondary/80 text-white rounded-2xl font-medium flex items-center justify-center gap-2 shadow-md btn-press disabled:opacity-50"
          :disabled="splitting"
          @click="requestSplitBill"
        >
          <Users v-if="!splitting" :size="18" />
          <Clock v-else class="animate-spin" :size="18" />
          <span>{{ splitting ? '发起中...' : '发起 AA 分摊' }}</span>
        </button>
        <p v-if="splitError" class="text-red-500 text-xs text-center mt-2">{{ splitError }}</p>
      </div>

      <div v-if="isSplitPaying && getMyPayment() && getMyPayment()!.status !== 'paid'" class="mb-6">
        <button
          class="w-full h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium flex items-center justify-center gap-2 shadow-md btn-press"
          @click="goPay(getMyPayment()!.id)"
        >
          <CreditCard :size="18" />
          <span>支付我的份额 {{ formatPrice(getMyPayment()!.amount) }}</span>
        </button>
      </div>

      <button
        class="w-full h-12 bg-white text-dark rounded-2xl font-medium text-base flex items-center justify-center gap-2 shadow-sm border border-dark/10 btn-press"
        @click="router.push('/')"
      >
        <Home :size="18" />
        <span>返回首页</span>
      </button>
    </div>

    <div
      v-if="showSplitConfirm"
      class="fixed inset-0 bg-black/50 flex items-end justify-center z-50"
      @click="showSplitConfirm = false"
    >
      <div
        class="w-full max-w-sm bg-white rounded-t-3xl p-6 slide-up"
        @click.stop
      >
        <h3 class="text-dark font-bold text-lg text-center mb-2">发起 AA 分摊</h3>
        <p class="text-dark/60 text-sm text-center mb-6">
          系统将根据当前在线的扫码人数，自动将总金额平均分摊到每个人
        </p>
        <div class="bg-cream/50 rounded-2xl p-4 mb-6">
          <div class="flex justify-between text-sm mb-2">
            <span class="text-dark/50">订单总金额</span>
            <span class="text-primary font-bold text-xl">{{ formatPrice(totalAmount) }}</span>
          </div>
          <div class="flex justify-between text-sm">
            <span class="text-dark/50">预计每人支付</span>
            <span class="text-dark font-medium">约 {{ formatPrice(Math.ceil(totalAmount / 2 * 100) / 100) }}</span>
          </div>
        </div>
        <div class="flex gap-3">
          <button
            class="flex-1 h-12 bg-dark/10 text-dark rounded-2xl font-medium btn-press"
            @click="showSplitConfirm = false"
          >
            取消
          </button>
          <button
            class="flex-1 h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium btn-press"
            @click="confirmSplitBill"
          >
            确认发起
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
