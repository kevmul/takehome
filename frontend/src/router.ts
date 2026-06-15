import { createRouter, createWebHashHistory } from 'vue-router'

import HomeView from '@/views/HomeView.vue'
import PlanView from './views/PlanView.vue'
import NotFoundView from './views/NotFoundView.vue'
import DefaultLayout from './layouts/DefaultLayout.vue'

const routes = [
  {
    path: '/', component: DefaultLayout, children: [
      { name: "Home", path: '', component: HomeView },
      { name: "Plan", path: '/plan/:planId', component: PlanView },
      { name: "NotFound", path: '/:pathMatch(.*)*', component: NotFoundView },
    ]
  }
]

export const router = createRouter({
  history: createWebHashHistory(),
  routes,
})
