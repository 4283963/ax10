import request from './index'
import type { Category, Dish } from '@/types'

export function getCategories() {
  return request.get<any, any>('/categories')
}

export function getDishes(categoryId?: number) {
  const params: any = {}
  if (categoryId) params.category_id = categoryId
  return request.get<any, any>('/dishes', { params })
}

export function getDishById(id: number) {
  return request.get<any, any>(`/dishes/${id}`)
}
