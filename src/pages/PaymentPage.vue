<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { CheckCircle, CreditCard, QrCode, Clock, Users, ArrowLeft } from 'lucide-vue-next'
import { getPayment, processPayment } from '@/api/payment'
import { formatPrice } from '@/lib/utils'
import type { Payment } from '@/types'

const route = useRoute()
const router = useRouter()

const paymentId = route.params.paymentId as string
const payment = ref<Payment | null>(null)
const loading = ref(true)
const paying = ref(false)
const paid = ref(false)
const selectedMethod = ref<'wechat' | 'alipay'>('wechat')
const errorMsg = ref('')

onMounted(async () => {
  try {
    const data = await getPayment(paymentId) as any
    payment.value = data
  } catch (err: any) {
    errorMsg.value = err.message || '获取支付信息失败'
  } finally {
    loading.value = false
  }
})

async function handlePay() {
  if (!payment.value || paying.value) return
  paying.value = true
  errorMsg.value = ''

  try {
    await processPayment(paymentId, {
      payMethod: selectedMethod.value,
      transactionId: `TXN${Date.now()}`,
    })
    paid.value = true
  } catch (err: any) {
    errorMsg.value = err.message || '支付失败，请重试'
  } finally {
    paying.value = false
  }
}

function handleBack() {
  router.push('/')
}
</script>

<template>
  <div class="min-h-screen bg-cream">
    <div class="bg-white shadow-sm sticky top-0 z-10">
      <div class="flex items-center px-4 py-3">
        <button
          class="w-11 h-11 flex items-center justify-center"
          @click="handleBack"
        >
          <ArrowLeft :size="22" class="text-dark" />
        </button>
        <h1 class="flex-1 text-center text-dark font-bold text-lg mr-11">支付订单</h1>
      </div>
    </div>

    <div v-if="loading" class="flex items-center justify-center py-20">
      <div class="animate-spin w-8 h-8 border-2 border-primary border-t-transparent rounded-full" />
    </div>

    <div v-else-if="errorMsg && !payment" class="text-center py-20">
      <p class="text-dark/60 mb-4">{{ errorMsg }}</p>
      <button
        class="px-6 py-2 bg-primary text-white rounded-full text-sm btn-press"
        @click="handleBack"
      >
        返回首页
      </button>
    </div>

    <div v-else-if="paid && payment" class="px-4 py-8">
      <div class="bg-white rounded-3xl p-8 text-center shadow-sm mb-6">
        <div class="w-20 h-20 bg-green-500/10 rounded-full flex items-center justify-center mx-auto mb-4">
          <CheckCircle :size="48" class="text-green-500" />
        </div>
        <h2 class="text-dark text-xl font-bold mb-2">支付成功！</h2>
        <p class="text-dark/50 text-sm">你已完成 AA 分摊支付</p>
      </div>

      <div class="bg-white rounded-2xl p-5 shadow-sm mb-6">
        <div class="flex justify-between text-sm mb-3">
          <span class="text-dark/50">支付金额</span>
          <span class="text-primary font-bold text-xl">{{ formatPrice(payment.amount) }}</span>
        </div>
        <div class="flex justify-between text-sm mb-3">
          <span class="text-dark/50">支付方式</span>
          <span class="text-dark">{{ selectedMethod === 'wechat' ? '微信支付' : '支付宝' }}</span>
        </div>
        <div class="flex justify-between text-sm mb-3">
          <span class="text-dark/50">订单号</span>
          <span class="text-dark font-mono text-xs">{{ payment.orderId }}</span>
        </div>
        <div class="flex justify-between text-sm">
          <span class="text-dark/50">支付时间</span>
          <span class="text-dark">{{ payment.payTime || new Date().toLocaleString() }}</span>
        </div>
      </div>

      <button
        class="w-full h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium btn-press"
        @click="handleBack"
      >
        返回首页
      </button>
    </div>

    <div v-else-if="payment" class="px-4 py-6">
      <div class="bg-white rounded-3xl p-8 text-center shadow-sm mb-6">
        <div class="w-16 h-16 bg-primary/10 rounded-2xl flex items-center justify-center mx-auto mb-4">
          <Users :size="28" class="text-primary" />
        </div>
        <p class="text-dark/50 text-sm mb-1">AA 分摊金额</p>
        <p class="text-primary font-bold text-4xl">{{ formatPrice(payment.amount) }}</p>
      </div>

      <div class="bg-white rounded-2xl p-5 shadow-sm mb-6">
        <div class="flex justify-between text-sm mb-3">
          <span class="text-dark/50">桌号</span>
          <span class="text-dark font-medium">{{ payment.tableId }}</span>
        </div>
        <div class="flex justify-between text-sm mb-3">
          <span class="text-dark/50">订单号</span>
          <span class="text-dark font-mono text-xs">{{ payment.orderId }}</span>
        </div>
        <div class="flex justify-between text-sm">
          <span class="text-dark/50">支付人</span>
          <span class="text-dark">{{ payment.userName }}</span>
        </div>
      </div>

      <div class="bg-white rounded-2xl p-5 shadow-sm mb-8">
        <h3 class="text-dark font-bold text-base mb-4">选择支付方式</h3>
        <div class="space-y-3">
          <div
            class="flex items-center gap-3 p-4 rounded-xl border-2 cursor-pointer transition-all"
            :class="selectedMethod === 'wechat' ? 'border-primary bg-primary/5' : 'border-transparent bg-cream/30'"
            @click="selectedMethod = 'wechat'"
          >
            <div class="w-10 h-10 bg-green-500 rounded-xl flex items-center justify-center">
              <span class="text-white font-bold text-sm">微</span>
            </div>
            <span class="text-dark font-medium flex-1">微信支付</span>
            <div
              class="w-5 h-5 rounded-full border-2 flex items-center justify-center"
              :class="selectedMethod === 'wechat' ? 'border-primary' : 'border-dark/20'"
            >
              <div
                v-if="selectedMethod === 'wechat'"
                class="w-3 h-3 rounded-full bg-primary"
              />
            </div>
          </div>
          <div
            class="flex items-center gap-3 p-4 rounded-xl border-2 cursor-pointer transition-all"
            :class="selectedMethod === 'alipay' ? 'border-primary bg-primary/5' : 'border-transparent bg-cream/30'"
            @click="selectedMethod = 'alipay'"
          >
            <div class="w-10 h-10 bg-blue-500 rounded-xl flex items-center justify-center">
              <span class="text-white font-bold text-sm">支</span>
            </div>
            <span class="text-dark font-medium flex-1">支付宝</span>
            <div
              class="w-5 h-5 rounded-full border-2 flex items-center justify-center"
              :class="selectedMethod === 'alipay' ? 'border-primary' : 'border-dark/20'"
            >
              <div
                v-if="selectedMethod === 'alipay'"
                class="w-3 h-3 rounded-full bg-primary"
              />
            </div>
          </div>
        </div>
      </div>

      <div v-if="errorMsg" class="text-red-500 text-sm text-center mb-4">
        {{ errorMsg }}
      </div>

      <button
        class="w-full h-12 bg-gradient-to-r from-primary to-primary/80 text-white rounded-2xl font-medium flex items-center justify-center gap-2 btn-press disabled:opacity-50"
        :disabled="paying"
        @click="handlePay"
      >
        <CreditCard v-if="!paying" :size="18" />
        <Clock v-else class="animate-spin" :size="18" />
        <span>{{ paying ? '支付中...' : `确认支付 ${formatPrice(payment.amount)}` }}</span>
      </button>

      <p class="text-center text-dark/40 text-xs mt-4">
        模拟支付环境，点击即完成支付
      </p>
    </div>
  </div>
</template>
