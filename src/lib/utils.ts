import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

export function formatPrice(price: number): string {
  return `¥${price.toFixed(2)}`
}

const categoryGradients: Record<string, string> = {
  '热门推荐': 'from-red-400 to-orange-400',
  '招牌菜': 'from-amber-400 to-yellow-400',
  '川菜': 'from-red-500 to-red-400',
  '粤菜': 'from-green-400 to-emerald-400',
  '汤品': 'from-yellow-400 to-amber-400',
  '主食': 'from-amber-400 to-orange-400',
  '饮品': 'from-blue-400 to-cyan-400',
  '甜品': 'from-pink-400 to-rose-400',
  '热菜': 'from-red-400 to-orange-400',
  '凉菜': 'from-green-400 to-emerald-400',
  '小吃': 'from-purple-400 to-violet-400',
}

export function getCategoryGradient(categoryName: string): string {
  return categoryGradients[categoryName] || 'from-gray-400 to-gray-500'
}

export function generateUserId(): string {
  return `user_${Date.now()}_${Math.random().toString(36).substring(2, 8)}`
}
