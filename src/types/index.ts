export interface Table {
  id: string
  tableNo: string
  roomName: string
  seatCount: number
  status: string
}

export interface Category {
  id: number
  name: string
  sort: number
  icon: string
}

export interface Dish {
  id: number
  categoryId: number
  name: string
  description: string
  price: number
  image: string
  sales: number
  status: string
  spicyLevel: number
  tags: string[]
}

export interface CartItem {
  dishId: number
  dishName: string
  price: number
  quantity: number
  addedBy: string
  addedAt: number
}

export interface Cart {
  tableId: string
  items: CartItem[]
  totalAmount: number
  totalCount: number
}

export interface OrderItem {
  dishId: number
  dishName: string
  price: number
  quantity: number
  subtotal: number
  addedBy: string
}

export interface Order {
  id: string
  tableId: string
  tableNo: string
  roomName: string
  items: OrderItem[]
  totalAmount: number
  status: string
  customerCount: number
  remark: string
  submittedBy: string
  createdAt: string
}

export type PaymentStatus = 'pending' | 'paid' | 'failed' | 'refunded'
export type OrderStatus =
  | 'pending'
  | 'confirmed'
  | 'preparing'
  | 'served'
  | 'split_paying'
  | 'paid'
  | 'completed'
  | 'cancelled'

export interface Payment {
  id: string
  orderId: string
  tableId: string
  userId: string
  userName: string
  amount: number
  status: PaymentStatus
  payMethod: string
  payTime: string | null
  transactionId: string
  createdAt: string
  updatedAt: string
}

export interface SplitPayInfo {
  orderId: string
  tableId: string
  totalAmount: number
  personCount: number
  perPerson: number
  remainder: number
  payments: Payment[]
}

export interface SplitPayRequest {
  orderId: string
  userId: string
}

export interface ProcessPaymentRequest {
  payMethod: string
  transactionId: string
}

export interface OnlineUser {
  userId: string
  userName: string
}

export interface WsMessage {
  type: string
  data: any
  timestamp: number
}
