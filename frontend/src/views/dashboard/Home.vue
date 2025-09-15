<template>
  <div class="dashboard-home">
    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-icon users">
            <el-icon size="24"><UserFilled /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.totalUsers }}</div>
            <div class="stat-label">总用户数</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-icon clients">
            <el-icon size="24"><Monitor /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.totalClients }}</div>
            <div class="stat-label">客户端数</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-icon logins">
            <el-icon size="24"><TrendCharts /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.todayLogins }}</div>
            <div class="stat-label">今日登录</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card">
          <div class="stat-icon sessions">
            <el-icon size="24"><Connection /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.activeSessions }}</div>
            <div class="stat-label">活跃会话</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 内容区域 -->
    <el-row :gutter="20" class="content-row">
      <!-- 最近登录 -->
      <el-col :xs="24" :lg="12">
        <el-card class="content-card">
          <template #header>
            <div class="card-header">
              <span class="card-title">最近登录</span>
              <el-button type="text" @click="$router.push('/dashboard/logs')">
                查看全部
              </el-button>
            </div>
          </template>
          
          <div class="login-list">
            <div 
              v-for="login in recentLogins" 
              :key="login.id"
              class="login-item"
            >
              <el-avatar 
                :size="32" 
                :src="login.user?.avatar || '/static/img/default-avatar.png'"
              >
                <el-icon><User /></el-icon>
              </el-avatar>
              <div class="login-info">
                <div class="login-user">{{ login.user?.username }}</div>
                <div class="login-details">
                  {{ login.login_type === 'oauth' ? '第三方登录' : '密码登录' }} · 
                  {{ formatTime(login.created_at) }}
                </div>
              </div>
              <div class="login-status">
                <el-tag 
                  :type="login.login_type === 'oauth' ? 'success' : 'primary'"
                  size="small"
                >
                  {{ login.login_type === 'oauth' ? 'OAuth' : 'Password' }}
                </el-tag>
              </div>
            </div>
            
            <div v-if="recentLogins.length === 0" class="empty-state">
              <el-icon size="48" color="#c0c4cc"><Document /></el-icon>
              <p>暂无登录记录</p>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <!-- 系统状态 -->
      <el-col :xs="24" :lg="12">
        <el-card class="content-card">
          <template #header>
            <div class="card-header">
              <span class="card-title">系统状态</span>
            </div>
          </template>
          
          <div class="status-list">
            <div class="status-item">
              <div class="status-indicator online"></div>
              <span class="status-label">数据库连接</span>
              <span class="status-value">正常</span>
            </div>
            <div class="status-item">
              <div class="status-indicator online"></div>
              <span class="status-label">Redis缓存</span>
              <span class="status-value">正常</span>
            </div>
            <div class="status-item">
              <div class="status-indicator online"></div>
              <span class="status-label">API服务</span>
              <span class="status-value">正常</span>
            </div>
            <div class="status-item">
              <div class="status-indicator online"></div>
              <span class="status-label">文件存储</span>
              <span class="status-value">正常</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 快速操作 -->
    <el-card class="quick-actions-card">
      <template #header>
        <div class="card-header">
          <span class="card-title">快速操作</span>
        </div>
      </template>
      
      <div class="quick-actions">
        <el-button 
          type="primary" 
          @click="$router.push('/dashboard/users')"
          v-if="authStore.hasPermission('user:read')"
        >
          <el-icon><UserFilled /></el-icon>
          用户管理
        </el-button>
        
        <el-button 
          @click="$router.push('/dashboard/clients')"
          v-if="authStore.hasPermission('client:manage')"
        >
          <el-icon><Monitor /></el-icon>
          客户端管理
        </el-button>
        
        <el-button 
          @click="$router.push('/dashboard/roles')"
          v-if="authStore.hasPermission('role:manage')"
        >
          <el-icon><UserFilled /></el-icon>
          角色权限
        </el-button>
        
        <el-button 
          @click="$router.push('/dashboard/logs')"
          v-if="authStore.hasPermission('system:admin')"
        >
          <el-icon><Document /></el-icon>
          登录日志
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  UserFilled,
  Monitor,
  TrendCharts,
  Connection,
  User,
  Document
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import dayjs from 'dayjs'

const authStore = useAuthStore()

console.log(authStore)

const stats = reactive({
  totalUsers: 0,
  totalClients: 0,
  todayLogins: 0,
  activeSessions: 0
})

const recentLogins = ref([])

const formatTime = (time) => {
  return dayjs(time).fromNow()
}

const loadDashboardData = async () => {
  try {
    // 模拟加载数据
    // 实际项目中应该调用API获取真实数据
    stats.totalUsers = 1250
    stats.totalClients = 8
    stats.todayLogins = 156
    stats.activeSessions = 23
    
    // 模拟最近登录数据
    recentLogins.value = [
      {
        id: 1,
        user: { username: 'admin', avatar: null },
        login_type: 'password',
        created_at: new Date(Date.now() - 5 * 60 * 1000)
      },
      {
        id: 2,
        user: { username: 'user001', avatar: null },
        login_type: 'oauth',
        created_at: new Date(Date.now() - 15 * 60 * 1000)
      },
      {
        id: 3,
        user: { username: 'test_user', avatar: null },
        login_type: 'password',
        created_at: new Date(Date.now() - 30 * 60 * 1000)
      }
    ]
  } catch (error) {
    console.error('Load dashboard data error:', error)
    ElMessage.error('加载数据失败')
  }
}

onMounted(() => {
  loadDashboardData()
})
</script>

<style lang="scss" scoped>
.dashboard-home {
  .stats-row {
    margin-bottom: 20px;
  }
  
  .content-row {
    margin-bottom: 20px;
  }
}

.stat-card {
  background: var(--el-bg-color);
  border-radius: 8px;
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  box-shadow: var(--el-box-shadow-light);
  transition: transform 0.3s ease;
  
  &:hover {
    transform: translateY(-2px);
  }
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  
  &.users {
    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  }
  
  &.clients {
    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  }
  
  &.logins {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
  }
  
  &.sessions {
    background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
  }
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 24px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1.2;
}

.stat-label {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
}

.content-card {
  height: 100%;
  
  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  
  .card-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
}

.login-list {
  .login-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
    
    &:last-child {
      border-bottom: none;
    }
  }
  
  .login-info {
    flex: 1;
  }
  
  .login-user {
    font-size: 14px;
    font-weight: 500;
    color: var(--el-text-color-primary);
  }
  
  .login-details {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
  }
}

.status-list {
  .status-item {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);
    
    &:last-child {
      border-bottom: none;
    }
  }
  
  .status-indicator {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    
    &.online {
      background-color: var(--el-color-success);
    }
    
    &.offline {
      background-color: var(--el-color-danger);
    }
  }
  
  .status-label {
    flex: 1;
    font-size: 14px;
    color: var(--el-text-color-primary);
  }
  
  .status-value {
    font-size: 14px;
    color: var(--el-text-color-secondary);
  }
}

.quick-actions-card {
  .quick-actions {
    display: flex;
    gap: 12px;
    flex-wrap: wrap;
  }
}

.empty-state {
  text-align: center;
  padding: 40px 20px;
  color: var(--el-text-color-secondary);
  
  p {
    margin-top: 12px;
    font-size: 14px;
  }
}

@media (max-width: 768px) {
  .stat-card {
    margin-bottom: 16px;
  }
  
  .quick-actions {
    justify-content: center;
  }
}
</style>
