import { createRouter, createWebHistory } from 'vue-router'
import ReservationView from './views/ReservationView.vue'
import QueryView from './views/QueryView.vue'
import ReservationDetailView from './views/ReservationDetailView.vue'
import GuideView from './views/GuideView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/reservation' },
    { path: '/reservation', name: 'reservation', component: ReservationView },
    { path: '/query', name: 'query', component: QueryView },
    { path: '/reservation/:id', name: 'reservation-detail', component: ReservationDetailView },
    { path: '/guide', name: 'guide', component: GuideView },
  ],
})
