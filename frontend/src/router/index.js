import { createRouter, createWebHistory } from 'vue-router'
import QuestionList from '../views/QuestionList.vue'
import AddQuestion from '../views/AddQuestion.vue'

const routes = [
  { path: '/', component: QuestionList },
  { path: '/add', component: AddQuestion },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router
