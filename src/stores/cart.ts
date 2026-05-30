import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CartItem } from '@/types'

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])

  const totalAmount = computed(() =>
    items.value.reduce((sum, item) => {
      const price = Math.max(0, item.price)
      const qty = Math.max(0, Math.min(99, item.quantity))
      return sum + price * qty
    }, 0)
  )

  const totalCount = computed(() =>
    items.value.reduce((sum, item) => {
      const qty = Math.max(0, Math.min(99, item.quantity))
      return sum + qty
    }, 0)
  )

  function addItem(dish: { id: number; name: string; price: number }, addedBy: string) {
    const existing = items.value.find((i) => i.dishId === dish.id)
    if (existing) {
      const newQty = Math.min(99, existing.quantity + 1)
      existing.quantity = newQty
    } else {
      items.value.push({
        dishId: dish.id,
        dishName: dish.name,
        price: Math.max(0, dish.price),
        quantity: 1,
        addedBy,
        addedAt: Date.now(),
      })
    }
  }

  function removeItem(dishId: number) {
    const index = items.value.findIndex((i) => i.dishId === dishId)
    if (index > -1) {
      items.value.splice(index, 1)
    }
  }

  function updateQuantity(dishId: number, quantity: number) {
    const safeQty = Math.max(0, Math.min(99, quantity))
    const item = items.value.find((i) => i.dishId === dishId)
    if (item) {
      if (safeQty <= 0) {
        removeItem(dishId)
      } else {
        item.quantity = safeQty
      }
    }
  }

  function clearCart() {
    items.value = []
  }

  function syncCart(serverItems: CartItem[]) {
    const validItems: CartItem[] = []
    for (const item of serverItems) {
      if (item.quantity > 0 && item.quantity <= 99) {
        validItems.push({
          ...item,
          price: Math.max(0, item.price),
          quantity: Math.max(1, Math.min(99, item.quantity)),
        })
      }
    }
    items.value = validItems
  }

  return {
    items,
    totalAmount,
    totalCount,
    addItem,
    removeItem,
    updateQuantity,
    clearCart,
    syncCart,
  }
})
