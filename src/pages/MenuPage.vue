<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Users } from 'lucide-vue-next'
import CategoryNav from '@/components/CategoryNav.vue'
import DishCard from '@/components/DishCard.vue'
import CartBar from '@/components/CartBar.vue'
import CartPopup from '@/components/CartPopup.vue'
import SyncToast from '@/components/SyncToast.vue'
import { useCart } from '@/composables/useCart'
import { useWebSocket } from '@/composables/useWebSocket'
import { useUserStore } from '@/stores/user'
import { getCategories, getDishes } from '@/api/dish'
import type { Category, Dish, WsMessage } from '@/types'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const { totalCount } = useCart()
const { connect, disconnect, onMessage } = useWebSocket()

const tableId = route.params.tableId as string
const categories = ref<Category[]>([])
const dishes = ref<Dish[]>([])
const activeCategory = ref(0)
const showCart = ref(false)
const onlineCount = ref(1)
const toastRef = ref<InstanceType<typeof SyncToast> | null>(null)

const fallbackCategories: Category[] = [
  { id: 1, name: '热门推荐', sort: 1, icon: '🔥' },
  { id: 2, name: '招牌菜', sort: 2, icon: '⭐' },
  { id: 3, name: '川菜', sort: 3, icon: '�️' },
  { id: 4, name: '粤菜', sort: 4, icon: '🥘' },
  { id: 5, name: '汤品', sort: 5, icon: '🍲' },
  { id: 6, name: '主食', sort: 6, icon: '�' },
  { id: 7, name: '饮品', sort: 7, icon: '🥤' },
]

const fallbackDishes: Dish[] = [
  { id: 1, categoryId: 1, name: '鱼香肉丝', description: '经典川菜，酸甜微辣，下饭神器', price: 38, image: '', sales: 1256, status: 'on', spicyLevel: 2, tags: ['招牌', '热销'] },
  { id: 2, categoryId: 1, name: '宫保鸡丁', description: '鸡肉嫩滑，花生酥脆', price: 42, image: '', sales: 987, status: 'on', spicyLevel: 2, tags: ['热销'] },
  { id: 3, categoryId: 2, name: '水煮鱼', description: '鲜嫩鱼片，麻辣过瘾', price: 68, image: '', sales: 856, status: 'on', spicyLevel: 3, tags: ['招牌', '辣'] },
  { id: 4, categoryId: 3, name: '麻婆豆腐', description: '麻辣鲜香，豆腐嫩滑', price: 28, image: '', sales: 1123, status: 'on', spicyLevel: 3, tags: ['辣'] },
  { id: 5, categoryId: 4, name: '白切鸡', description: '皮脆肉嫩，原汁原味', price: 58, image: '', sales: 567, status: 'on', spicyLevel: 0, tags: ['清淡'] },
  { id: 6, categoryId: 5, name: '番茄蛋汤', description: '家常美味，酸甜可口', price: 22, image: '', sales: 2345, status: 'on', spicyLevel: 0, tags: ['清淡'] },
  { id: 7, categoryId: 6, name: '扬州炒饭', description: '粒粒分明，营养丰富', price: 25, image: '', sales: 1567, status: 'on', spicyLevel: 0, tags: [] },
  { id: 8, categoryId: 7, name: '鲜榨橙汁', description: '新鲜橙子现榨', price: 18, image: '', sales: 890, status: 'on', spicyLevel: 0, tags: ['冷饮'] },
]

async function loadData() {
  try {
    const cats = await getCategories() as any
    categories.value = Array.isArray(cats) ? cats : (cats?.items || cats?.data || fallbackCategories)
  } catch {
    categories.value = fallbackCategories
  }

  try {
    const ds = await getDishes() as any
    dishes.value = Array.isArray(ds) ? ds : (ds?.items || ds?.data || fallbackDishes)
  } catch {
    dishes.value = fallbackDishes
  }

  if (categories.value.length > 0) {
    activeCategory.value = categories.value[0].id
  }
}

onMounted(() => {
  loadData()

  if (userStore.userId && userStore.tableId) {
    const wsUrl = `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/ws/ordering/${userStore.tableId}/${userStore.userId}`
    connect(wsUrl)
  }

  onMessage((msg: WsMessage) => {
    if (msg.type === 'item_added' || msg.type === 'item_updated' || msg.type === 'item_removed' || msg.type === 'cart_cleared') {
      if (msg.data?.addedBy && msg.data?.dishName && msg.data.addedBy !== userStore.userName) {
        toastRef.value?.show(`${msg.data.addedBy}刚刚添加了${msg.data.dishName}`)
      }
    }
    if (msg.type === 'item_added' && msg.data?.userName) {
      onlineCount.value = Math.max(onlineCount.value, 1)
    }
  })
})

onUnmounted(() => {
  disconnect()
})

const filteredDishes = ref<Dish[]>([])

watch(activeCategory, (newId) => {
  filteredDishes.value = dishes.value.filter((d) => d.categoryId === newId)
}, { immediate: true })

function getActiveCategoryName(): string {
  const cat = categories.value.find((c) => c.id === activeCategory.value)
  return cat?.name || ''
}

function handleCheckout() {
  showCart.value = false
  router.push(`/order/${tableId}`)
}
</script>

<template>
  <div class="min-h-screen bg-cream pb-24">
    <div class="bg-white sticky top-0 z-30 shadow-sm">
      <div class="flex items-center justify-between px-4 py-3">
        <button
          class="w-11 h-11 flex items-center justify-center"
          @click="router.push('/')"
        >
          <ArrowLeft :size="22" class="text-dark" />
        </button>
        <h1 class="text-dark font-bold text-lg">{{ tableId }}桌</h1>
        <div class="flex items-center gap-1 text-dark/60 text-sm w-11 h-11 justify-center">
          <Users :size="16" />
          <span>{{ onlineCount }}</span>
        </div>
      </div>
      <CategoryNav
        :categories="categories"
        :active-id="activeCategory"
        @select="activeCategory = $event"
      />
    </div>

    <div class="px-4 py-3 space-y-3">
      <DishCard
        v-for="dish in filteredDishes"
        :key="dish.id"
        :dish="dish"
        :category-name="getActiveCategoryName()"
      />
      <div v-if="filteredDishes.length === 0" class="text-center text-dark/40 py-16">
        暂无菜品
      </div>
    </div>

    <CartBar
      v-if="totalCount > 0"
      :on-click="() => (showCart = true)"
    />
    <CartPopup
      :visible="showCart"
      :on-close="() => (showCart = false)"
      :on-checkout="handleCheckout"
    />
    <SyncToast ref="toastRef" />
  </div>
</template>
