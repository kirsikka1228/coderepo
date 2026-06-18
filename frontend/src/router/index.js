import { createRouter, createWebHistory } from 'vue-router'
import AppLayout from '../components/AppLayout.vue'

const routes = [
  { path: '/', name: 'Home', component: () => import('../views/HomeView.vue') },
  { path: '/login', name: 'Login', component: () => import('../views/LoginView.vue'), meta: { guest: true } },
  { path: '/register', name: 'Register', component: () => import('../views/RegisterView.vue'), meta: { guest: true } },
  {
    path: '/',
    component: AppLayout,
    meta: { auth: true },
    children: [
      { path: 'dashboard', name: 'Dashboard', component: () => import('../views/DashboardView.vue') },
      { path: 'profile', name: 'Profile', component: () => import('../views/ProfileView.vue') },
      { path: ':owner/:repo', name: 'Repo', component: () => import('../views/RepoView.vue') },
      { path: ':owner/:repo/blob/:pathMatch(.*)', name: 'FileBlob', component: () => import('../views/FileView.vue') },
      { path: ':owner/:repo/mrs', name: 'MRList', component: () => import('../views/MRListView.vue') },
      { path: ':owner/:repo/mr/:id', name: 'MRDetail', component: () => import('../views/MRDetailView.vue') },
      { path: ':owner/:repo/commit/:hash', name: 'Commit', component: () => import('../views/CommitView.vue') },
    ]
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('gitua_token')
  if (to.meta.auth && !token) return next('/login')
  if (to.meta.guest && token) return next('/dashboard')
  next()
})

export default router
