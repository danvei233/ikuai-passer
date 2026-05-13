import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('./views/UserLoginView.vue'),
    },
    {
      path: '/user',
      component: () => import('./views/UserDashboardView.vue'),
      meta: { requiresUser: true },
    },
    {
      path: '/admin/login',
      component: () => import('./views/LoginView.vue'),
    },
    {
      path: '/admin/:section?',
      component: () => import('./views/AdminView.vue'),
      meta: { requiresAdmin: true },
    },
  ],
})

router.beforeEach((to) => {
  const adminToken = localStorage.getItem('ikuaipasser_admin_token')
  const userToken = localStorage.getItem('ikuaipasser_user_token')

  if (to.meta.requiresAdmin && !adminToken) {
    return '/admin/login'
  }
  if (to.meta.requiresUser && !userToken) {
    return '/'
  }
  if (to.path === '/admin/login' && adminToken) {
    return '/admin/dashboard'
  }
  if (to.path === '/' && userToken) {
    return '/user'
  }
  if (to.path === '/admin') {
    return '/admin/dashboard'
  }
  return true
})

export default router
