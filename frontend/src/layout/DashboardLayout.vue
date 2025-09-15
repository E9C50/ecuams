<template>
  <div class="dashboard-layout">
    <!-- 侧边栏 -->
    <el-aside 
      :width="sidebarWidth" 
      class="sidebar"
      :class="{ 'sidebar-collapsed': collapsed }"
    >
      <div class="sidebar-header">
        <div class="logo">
          <el-icon size="24" color="#409eff">
            <Lock />
          </el-icon>
          <span v-show="!collapsed">UAMS</span>
        </div>
      </div>
      
      <el-menu
        :default-active="activeMenu"
        :collapse="collapsed"
        :unique-opened="true"
        router
        class="sidebar-menu"
      >
        <el-menu-item index="/dashboard">
          <el-icon><Monitor /></el-icon>
          <template #title>控制台</template>
        </el-menu-item>
        
        <el-menu-item index="/dashboard/profile">
          <el-icon><User /></el-icon>
          <template #title>个人资料</template>
        </el-menu-item>
        
        <el-menu-item 
          index="/dashboard/users" 
          v-if="authStore.hasPermission('user:read')"
        >
          <el-icon><UserFilled /></el-icon>
          <template #title>用户管理</template>
        </el-menu-item>
        
        <el-menu-item 
          index="/dashboard/clients" 
          v-if="authStore.hasPermission('client:manage')"
        >
          <el-icon><Monitor /></el-icon>
          <template #title>客户端管理</template>
        </el-menu-item>
        
        <el-menu-item 
          index="/dashboard/roles" 
          v-if="authStore.hasPermission('role:manage')"
        >
          <el-icon><UserFilled /></el-icon>
          <template #title>角色权限</template>
        </el-menu-item>
        
        <el-menu-item 
          index="/dashboard/logs" 
          v-if="authStore.hasPermission('system:admin')"
        >
          <el-icon><Document /></el-icon>
          <template #title>登录日志</template>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <!-- 主内容区 -->
    <el-container class="main-container">
      <!-- 顶部导航栏 -->
      <el-header class="topbar">
        <div class="topbar-left">
          <el-button 
            type="text" 
            @click="toggleSidebar"
            class="sidebar-toggle"
          >
            <el-icon size="20">
              <Fold v-if="!collapsed" />
              <Expand v-else />
            </el-icon>
          </el-button>
          <h1 class="page-title">{{ pageTitle }}</h1>
        </div>
        
        <div class="topbar-right">
          <!-- 主题切换 -->
          <el-button 
            type="text" 
            @click="toggleTheme"
            class="theme-toggle"
          >
            <el-icon size="18">
              <Sunny v-if="isDark" />
              <Moon v-else />
            </el-icon>
          </el-button>
          
          <!-- 用户菜单 -->
          <el-dropdown @command="handleUserCommand" trigger="click">
            <div class="user-menu">
              <el-avatar 
                :size="32" 
                :src="authStore.userInfo?.avatar || '/static/img/default-avatar.png'"
                class="user-avatar"
              >
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="user-info">
                <span class="user-name">{{ authStore.userInfo?.nickname || authStore.userInfo?.username }}</span>
                <span class="user-role">{{ userRoleText }}</span>
              </div>
              <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon>
                  个人资料
                </el-dropdown-item>
                <el-dropdown-item command="settings">
                  <el-icon><Setting /></el-icon>
                  系统设置
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- 页面内容 -->
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </div>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Lock,
  Monitor,
  User,
  UserFilled,
  Document,
  Fold,
  Expand,
  Sunny,
  Moon,
  ArrowDown,
  Setting,
  SwitchButton
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const collapsed = ref(false)

const sidebarWidth = computed(() => collapsed.value ? '64px' : '240px')

const activeMenu = computed(() => route.path)

const pageTitle = computed(() => {
  const titleMap = {
    '/dashboard': '控制台',
    '/dashboard/profile': '个人资料',
    '/dashboard/users': '用户管理',
    '/dashboard/clients': '客户端管理',
    '/dashboard/roles': '角色权限管理',
    '/dashboard/logs': '登录日志'
  }
  return titleMap[route.path] || 'UAMS'
})

const userRoleText = computed(() => {
  if (!authStore.roles || authStore.roles.length === 0) return '普通用户'
  return authStore.roles.map(role => role.name).join(', ')
})

const isDark = ref(false)

const toggleSidebar = () => {
  collapsed.value = !collapsed.value
}

const toggleTheme = () => {
  isDark.value = !isDark.value
  const html = document.documentElement
  if (isDark.value) {
    html.classList.add('dark')
  } else {
    html.classList.remove('dark')
  }
}

const handleUserCommand = async (command) => {
  switch (command) {
    case 'profile':
      router.push('/dashboard/profile')
      break
    case 'settings':
      ElMessage.info('设置功能开发中...')
      break
    case 'logout':
      try {
        await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        await authStore.logout()
        router.push('/login')
        ElMessage.success('已退出登录')
      } catch (error) {
        // 用户取消
      }
      break
  }
}

// 监听路由变化，更新页面标题
watch(() => route.path, (newPath) => {
  document.title = `${pageTitle.value} - UAMS统一认证管理系统`
})
</script>

<style lang="scss" scoped>
.dashboard-layout {
  height: 100vh;
  display: flex;
}

.sidebar {
  background: var(--el-bg-color);
  border-right: 1px solid var(--el-border-color-light);
  transition: width 0.3s ease;
  overflow: hidden;
  
  &.sidebar-collapsed {
    .logo span {
      opacity: 0;
    }
  }
}

.sidebar-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 1px solid var(--el-border-color-light);
  padding: 0 20px;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  
  span {
    transition: opacity 0.3s ease;
  }
}

.sidebar-menu {
  border: none;
  height: calc(100vh - 60px);
  
  :deep(.el-menu-item) {
    height: 48px;
    line-height: 48px;
    
    &.is-active {
      background-color: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
    }
  }
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.topbar {
  height: 60px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.sidebar-toggle {
  padding: 8px;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.theme-toggle {
  padding: 8px;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
}

.user-menu {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.3s ease;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
}

.user-info {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  
  .user-name {
    font-size: 14px;
    font-weight: 500;
    color: var(--el-text-color-primary);
    line-height: 1.2;
  }
  
  .user-role {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.2;
  }
}

.dropdown-icon {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.main-content {
  background: var(--el-bg-color-page);
  padding: 20px;
  overflow-y: auto;
}

@media (max-width: 768px) {
  .sidebar {
    position: fixed;
    left: 0;
    top: 0;
    height: 100vh;
    z-index: 1000;
    transform: translateX(-100%);
    transition: transform 0.3s ease;
    
    &:not(.sidebar-collapsed) {
      transform: translateX(0);
    }
  }
  
  .main-container {
    margin-left: 0;
  }
  
  .topbar-left {
    .page-title {
      display: none;
    }
  }
  
  .user-info {
    display: none;
  }
}
</style>
