import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/login', name: 'Login', component: () => import('../views/LoginView.vue'), meta: { guest: true } },
  { path: '/register', name: 'Register', component: () => import('../views/RegisterView.vue'), meta: { guest: true } },
  { path: '/dashboard', name: 'Dashboard', component: () => import('../views/DashboardView.vue'), meta: { auth: true } },
  { path: '/:owner/:repo', name: 'Repo', component: () => import('../views/RepoView.vue'), meta: { auth: true } },
  { path: '/:owner/:repo/blob/*', name: 'FileBlob', component: () => import('../views/FileView.vue'), meta: { auth: true } },
  { path: '/:owner/:repo/mrs', name: 'MRList', component: () => import('../views/MRListView.vue'), meta: { auth: true } },
  { path: '/:owner/:repo/mr/:id', name: 'MRDetail', component: () => import('../views/MRDetailView.vue'), meta: { auth: true } },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
]

const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('gitua_token')
  if (to.meta.auth && !token) return next('/login')
  if (to.meta.guest && token) return next('/dashboard')
  next()
})

export default router
