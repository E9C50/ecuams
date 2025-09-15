import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/',
    redirect: '/login'
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/auth/Login.vue'),
    meta: { 
      title: '登录',
      requiresAuth: false 
    }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/auth/Register.vue'),
    meta: { 
      title: '注册',
      requiresAuth: false 
    }
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/layout/DashboardLayout.vue'),
    meta: { 
      title: '控制台',
      requiresAuth: true 
    },
    children: [
      {
        path: '',
        name: 'DashboardHome',
        component: () => import('@/views/dashboard/Home.vue'),
        meta: { title: '控制台' }
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/user/Profile.vue'),
        meta: { title: '个人资料' }
      },
      {
        path: 'users',
        name: 'UserManagement',
        component: () => import('@/views/user/UserManagement.vue'),
        meta: { 
          title: '用户管理',
          permission: 'user:read'
        }
      },
      {
        path: 'clients',
        name: 'ClientManagement',
        component: () => import('@/views/client/ClientManagement.vue'),
        meta: { 
          title: '客户端管理',
          permission: 'client:manage'
        }
      },
      {
        path: 'roles',
        name: 'RoleManagement',
        component: () => import('@/views/role/RoleManagement.vue'),
        meta: { 
          title: '角色权限管理',
          permission: 'role:manage'
        }
      },
      {
        path: 'logs',
        name: 'LoginLogs',
        component: () => import('@/views/logs/LoginLogs.vue'),
        meta: { 
          title: '登录日志',
          permission: 'system:admin'
        }
      }
    ]
  },
  {
    path: '/oauth/callback',
    name: 'OAuthCallback',
    component: () => import('@/views/auth/OAuthCallback.vue'),
    meta: { 
      title: '第三方登录回调',
      requiresAuth: false 
    }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: { title: '页面不存在' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach(async (to, from, next) => {
  // 设置页面标题
  document.title = `${to.meta.title || 'UAMS'} - 统一认证管理系统`
  
  // 检查是否需要认证
  if (to.meta.requiresAuth !== false) {
    // 检查是否有token
    const token = localStorage.getItem('access_token') || document.cookie.includes('access_token')
    if (!token) {
      // 未登录，跳转到登录页
      next({
        path: '/login',
        query: { redirect: to.fullPath }
      })
      return
    }
    
    // 如果有权限要求，需要进一步检查
    if (to.meta.permission) {
      // 这里可以添加更详细的权限检查
      // 暂时允许通过，实际项目中应该从store或API获取用户权限
    }
  } else {
    // 登录页面，如果已登录则跳转到仪表板
    const token = localStorage.getItem('access_token') || document.cookie.includes('access_token')
    if (token && (to.path === '/login' || to.path === '/register')) {
      next('/dashboard')
      return
    }
  }
  
  next()
})

export default router
