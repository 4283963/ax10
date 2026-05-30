import request from './index'
import type { SplitPayRequest, ProcessPaymentRequest } from '@/types'

export function splitBill(tableId: string, data: SplitPayRequest) {
  return request.post<any, any>(`/payments/split/${tableId}`, data)
}

export function getPayment(paymentId: string) {
  return request.get<any, any>(`/payments/${paymentId}`)
}

export function processPayment(paymentId: string, data: ProcessPaymentRequest) {
  return request.post<any, any>(`/payments/${paymentId}/pay`, data)
}

export function getPaymentsByOrder(orderId: string) {
  return request.get<any, any>(`/payments/order/${orderId}`)
}
