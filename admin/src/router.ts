import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from './views/DashboardView.vue'
import ReservationListView from './views/ReservationListView.vue'
import ReservationDetailView from './views/ReservationDetailView.vue'
import DispatchView from './views/DispatchView.vue'
import InsurerManageView from './views/InsurerManageView.vue'
import RenewalView from './views/RenewalView.vue'
import SystemSettingsView from './views/SystemSettingsView.vue'
import NotificationView from './views/NotificationView.vue'
import AuditLogView from './views/AuditLogView.vue'
import ReportView from './views/ReportView.vue'
import AccessManagementView from './views/AccessManagementView.vue'
import LoginView from './views/LoginView.vue'
import { hasAuth } from './api'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView, meta: { title: '登录' } },
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', name: 'dashboard', component: DashboardView, meta: { title: '业务总览' } },
    { path: '/reservations', name: 'reservation-list', component: ReservationListView, meta: { title: '预约工单' } },
    { path: '/reservations/:id', name: 'reservation-detail', component: ReservationDetailView, meta: { title: '工单详情' } },
    { path: '/dispatch', name: 'dispatch', component: DispatchView, meta: { title: '分派管理' } },
    { path: '/insurers', name: 'insurer-manage', component: InsurerManageView, meta: { title: '保险公司管理' } },
    { path: '/renewals', name: 'renewals', component: RenewalView, meta: { title: '续保台账' } },
    { path: '/settings', name: 'settings', component: SystemSettingsView, meta: { title: '系统规则' } },
    { path: '/notifications', name: 'notifications', component: NotificationView, meta: { title: '通知中心' } },
    { path: '/audit-logs', name: 'audit-logs', component: AuditLogView, meta: { title: '操作审计' } },
    { path: '/reports', name: 'reports', component: ReportView, meta: { title: '运营报表' } },
    { path: '/access-control', name: 'access-control', component: AccessManagementView, meta: { title: '账号与权限' } },
  ],
})

router.beforeEach(to => {
  if (to.name !== 'login' && !hasAuth()) return { name: 'login' }
  if (to.name === 'login' && hasAuth()) return { name: 'dashboard' }
  return true
})
