import { createRouter, createWebHistory } from 'vue-router'
import WorkbenchView from './views/WorkbenchView.vue'
import OrderListView from './views/OrderListView.vue'
import OrderDetailView from './views/OrderDetailView.vue'
import ResultHistoryView from './views/ResultHistoryView.vue'
import LoginView from './views/LoginView.vue'
import { hasAuth } from './api'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { title: '登录' } },
    { path: '/', redirect: '/workbench' },
    { path: '/workbench', name: 'workbench', component: WorkbenchView, meta: { title: '工作台' } },
    { path: '/orders', name: 'order-list', component: OrderListView, meta: { title: '本公司工单' } },
    { path: '/orders/:id', name: 'order-detail', component: OrderDetailView, meta: { title: '工单处理' } },
    { path: '/history', name: 'result-history', component: ResultHistoryView, meta: { title: '承保记录' } },
  ],
})

router.beforeEach(to => {
  if (to.name !== 'login' && !hasAuth()) return { name: 'login' }
  if (to.name === 'login' && hasAuth()) return { name: 'workbench' }
  return true
})
