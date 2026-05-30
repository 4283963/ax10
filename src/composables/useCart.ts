import { computed, ref } from 'vue'
import { useCartStore } from '@/stores/cart'
import { useUserStore } from '@/stores/user'
import { addItemToCart, updateCartItem, removeCartItem as removeCartItemApi, clearCart as clearCartApi } from '@/api/cart'
import type { CartItem } from '@/types'

interface PendingRequest {
  type: 'add' | 'update' | 'remove' | 'clear'
  dishId?: number
  quantity?: number
  dish?: { id: number; name: string; price: number }
}

export function useCart() {
  const cartStore = useCartStore()
  const userStore = useUserStore()
  const syncError = ref<string | null>(null)

  const pendingRequests = ref<PendingRequest[]>([])
  const isProcessing = ref(false)

  const totalAmount = computed(() => cartStore.totalAmount)
  const totalCount = computed(() => cartStore.totalCount)
  const items = computed(() => cartStore.items)

  async function processQueue() {
    if (isProcessing.value || pendingRequests.value.length === 0) return

    isProcessing.value = true
    syncError.value = null

    while (pendingRequests.value.length > 0) {
      const req = pendingRequests.value.shift()!
      try {
        switch (req.type) {
          case 'add':
            if (req.dish) {
              await addItemToCart(userStore.tableId, {
                dishId: req.dish.id,
                quantity: 1,
                userId: userStore.userId,
                userName: userStore.userName,
              })
            }
            break
          case 'update':
            if (req.dishId !== undefined && req.quantity !== undefined) {
              await updateCartItem(userStore.tableId, {
                dishId: req.dishId,
                quantity: req.quantity,
                userId: userStore.userId,
              })
            }
            break
          case 'remove':
            if (req.dishId !== undefined) {
              await removeCartItemApi(userStore.tableId, {
                dishId: req.dishId,
                userId: userStore.userId,
              })
            }
            break
          case 'clear':
            await clearCartApi(userStore.tableId, userStore.userId)
            break
        }
      } catch (err: any) {
        syncError.value = err.message || 'Sync failed'
        console.error('Cart sync error:', err)
      }
    }

    isProcessing.value = false
  }

  function enqueue(req: PendingRequest) {
    if (req.type === 'clear') {
      pendingRequests.value = [{ type: 'clear' }]
    } else if (req.dishId !== undefined) {
      const existingIdx = pendingRequests.value.findIndex(
        (r) => r.dishId === req.dishId
      )
      if (existingIdx > -1) {
        pendingRequests.value.splice(existingIdx, 1)
      }
      pendingRequests.value.push(req)
    } else {
      pendingRequests.value.push(req)
    }
    processQueue()
  }

  async function addItem(dish: { id: number; name: string; price: number }) {
    cartStore.addItem(dish, userStore.userName)
    enqueue({ type: 'add', dish })
  }

  async function updateQuantity(dishId: number, quantity: number) {
    const safeQty = Math.max(0, Math.min(99, quantity))
    cartStore.updateQuantity(dishId, safeQty)
    enqueue({ type: 'update', dishId, quantity: safeQty })
  }

  async function removeItem(dishId: number) {
    cartStore.removeItem(dishId)
    enqueue({ type: 'remove', dishId })
  }

  async function clearAll() {
    cartStore.clearCart()
    enqueue({ type: 'clear' })
  }

  function syncCart(serverItems: CartItem[]) {
    cartStore.syncCart(serverItems)
  }

  function getItemQuantity(dishId: number): number {
    const item = cartStore.items.find((i) => i.dishId === dishId)
    return item ? Math.max(0, Math.min(99, item.quantity)) : 0
  }

  return {
    items,
    totalAmount,
    totalCount,
    addItem,
    updateQuantity,
    removeItem,
    clearAll,
    syncCart,
    getItemQuantity,
    syncError,
    isProcessing,
  }
}
