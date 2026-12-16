import { createRouter, createWebHistory } from 'vue-router'
import ControllerView from '../views/ControllerView.vue'
import OutputView from '../views/OutputView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/controller' },
    { path: '/controller', name: 'controller', component: ControllerView },
    { path: '/output', name: 'output', component: OutputView }
  ]
})

export default router
