import request from './index'

export function createOrder(data: {
  tableId: string
  customerCount: number
  remark: string
  submittedBy: string
}) {
  return request.post<any, any>('/orders', data)
}

export function getOrder(orderId: string) {
  return request.get<any, any>(`/orders/${orderId}`)
}
