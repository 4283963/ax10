import { createRouter, createWebHistory } from 'vue-router'
import HomePage from '@/pages/HomePage.vue'
import ScanPage from '@/pages/ScanPage.vue'
import MenuPage from '@/pages/MenuPage.vue'
import OrderConfirmPage from '@/pages/OrderConfirmPage.vue'
import OrderSuccessPage from '@/pages/OrderSuccessPage.vue'
import PaymentPage from '@/pages/PaymentPage.vue'

const routes = [
  {
    path: '/',
    name: 'home',
    component: HomePage,
  },
  {
    path: '/scan/:tableId',
    name: 'scan',
    component: ScanPage,
  },
  {
    path: '/menu/:tableId',
    name: 'menu',
    component: MenuPage,
  },
  {
    path: '/order/:tableId',
    name: 'order',
    component: OrderConfirmPage,
  },
  {
    path: '/order/success/:orderId',
    name: 'orderSuccess',
    component: OrderSuccessPage,
  },
  {
    path: '/pay/:paymentId',
    name: 'payment',
    component: PaymentPage,
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
