import request from './index'

export function getCart(tableId: string) {
  return request.get<any, any>(`/cart/${tableId}`)
}

export function addItemToCart(tableId: string, item: { dishId: number; quantity: number; userId: string; userName: string }) {
  return request.post<any, any>(`/cart/${tableId}/add`, item)
}

export function updateCartItem(tableId: string, data: { dishId: number; quantity: number; userId: string }) {
  return request.post<any, any>(`/cart/${tableId}/update`, data)
}

export function removeCartItem(tableId: string, data: { dishId: number; userId: string }) {
  return request.post<any, any>(`/cart/${tableId}/remove`, data)
}

export function clearCart(tableId: string, userId: string) {
  return request.post<any, any>(`/cart/${tableId}/clear`, { userId })
}
