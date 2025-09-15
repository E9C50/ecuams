<template>
  <div class="login-logs">
    <!-- 搜索和操作栏 -->
    <el-card class="search-card">
      <el-form :model="searchForm" :inline="true" class="search-form">
        <el-form-item label="用户名">
          <el-input 
            v-model="searchForm.username" 
            placeholder="请输入用户名"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        
        <el-form-item label="客户端">
          <el-select 
            v-model="searchForm.client_id" 
            placeholder="请选择客户端"
            clearable
          >
            <el-option 
              v-for="client in clientOptions" 
              :key="client.id"
              :label="client.name"
              :value="client.client_id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item label="登录方式">
          <el-select 
            v-model="searchForm.login_type" 
            placeholder="请选择登录方式"
            clearable
          >
            <el-option label="密码登录" value="password" />
            <el-option label="第三方登录" value="oauth" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="时间范围">
          <el-date-picker
            v-model="searchForm.dateRange"
            type="datetimerange"
            range-separator="至"
            start-placeholder="开始时间"
            end-placeholder="结束时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
          />
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleSearch">
            <el-icon><Search /></el-icon>
            搜索
          </el-button>
          <el-button @click="resetSearch">
            <el-icon><Refresh /></el-icon>
            重置
          </el-button>
        </el-form-item>
      </el-form>
      
      <div class="action-bar">
        <el-button 
          type="success" 
          @click="exportLogs"
          v-if="authStore.hasPermission('system:admin')"
        >
          <el-icon><Download /></el-icon>
          导出日志
        </el-button>
        
        <el-button 
          type="warning" 
          @click="cleanLogs"
          v-if="authStore.hasPermission('system:admin')"
        >
          <el-icon><Delete /></el-icon>
          清理日志
        </el-button>
      </div>
    </el-card>

    <!-- 统计信息 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :xs="24" :sm="6">
        <div class="stat-card">
          <div class="stat-icon total">
            <el-icon size="24"><TrendCharts /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.totalLogins }}</div>
            <div class="stat-label">总登录次数</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="6">
        <div class="stat-card">
          <div class="stat-icon today">
            <el-icon size="24"><Calendar /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.todayLogins }}</div>
            <div class="stat-label">今日登录</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="6">
        <div class="stat-card">
          <div class="stat-icon password">
            <el-icon size="24"><Lock /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.passwordLogins }}</div>
            <div class="stat-label">密码登录</div>
          </div>
        </div>
      </el-col>
      
      <el-col :xs="24" :sm="6">
        <div class="stat-card">
          <div class="stat-icon oauth">
            <el-icon size="24"><Platform /></el-icon>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.oauthLogins }}</div>
            <div class="stat-label">第三方登录</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 登录日志列表 -->
    <el-card class="table-card">
      <el-table
        v-loading="loading"
        :data="logList"
        stripe
        border
        height="500"
      >
        <el-table-column prop="id" label="ID" width="80" />
        
        <el-table-column label="用户" width="120">
          <template #default="{ row }">
            <div class="user-info">
              <el-avatar 
                :size="24" 
                :src="row.user?.avatar || '/static/img/default-avatar.png'"
              >
                <el-icon><User /></el-icon>
              </el-avatar>
              <span class="username">{{ row.user?.username }}</span>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="client_id" label="客户端" width="120">
          <template #default="{ row }">
            <el-tag size="small">{{ getClientName(row.client_id) }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="ip" label="IP地址" width="140" />
        
        <el-table-column prop="user_agent" label="用户代理" min-width="200" show-overflow-tooltip />
        
        <el-table-column label="登录方式" width="120">
          <template #default="{ row }">
            <el-tag 
              :type="row.login_type === 'oauth' ? 'success' : 'primary'"
              size="small"
            >
              {{ row.login_type === 'oauth' ? 'OAuth' : 'Password' }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" label="登录时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="text" 
              @click="viewDetails(row)"
            >
              详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 日志详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="登录详情"
      width="600px"
    >
      <div class="log-details" v-if="currentLog">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="用户ID">
            {{ currentLog.user?.id }}
          </el-descriptions-item>
          <el-descriptions-item label="用户名">
            {{ currentLog.user?.username }}
          </el-descriptions-item>
          <el-descriptions-item label="客户端ID">
            {{ currentLog.client_id }}
          </el-descriptions-item>
          <el-descriptions-item label="登录方式">
            <el-tag 
              :type="currentLog.login_type === 'oauth' ? 'success' : 'primary'"
              size="small"
            >
              {{ currentLog.login_type === 'oauth' ? '第三方登录' : '密码登录' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="IP地址">
            {{ currentLog.ip }}
          </el-descriptions-item>
          <el-descriptions-item label="登录时间">
            {{ formatTime(currentLog.created_at) }}
          </el-descriptions-item>
          <el-descriptions-item label="用户代理" :span="2">
            {{ currentLog.user_agent }}
          </el-descriptions-item>
        </el-descriptions>
      </div>
      
      <template #footer>
        <el-button @click="detailDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 清理日志对话框 -->
    <el-dialog
      v-model="cleanDialogVisible"
      title="清理日志"
      width="400px"
    >
      <el-form :model="cleanForm" label-width="100px">
        <el-form-item label="保留天数">
          <el-input-number 
            v-model="cleanForm.days" 
            :min="1" 
            :max="365"
            placeholder="请输入保留天数"
          />
          <div class="form-tip">将删除指定天数之前的日志记录</div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="cleanDialogVisible = false">取消</el-button>
        <el-button type="danger" :loading="cleaning" @click="confirmClean">
          确定清理
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Search,
  Refresh,
  Download,
  Delete,
  TrendCharts,
  Calendar,
  Lock,
  Platform,
  User
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { logsApi } from '@/api/logs'
import { clientApi } from '@/api/client'
import dayjs from 'dayjs'

const authStore = useAuthStore()

const loading = ref(false)
const cleaning = ref(false)
const detailDialogVisible = ref(false)
const cleanDialogVisible = ref(false)
const logList = ref([])
const clientOptions = ref([])
const currentLog = ref(null)

const searchForm = reactive({
  username: '',
  client_id: '',
  login_type: '',
  dateRange: []
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

const stats = reactive({
  totalLogins: 0,
  todayLogins: 0,
  passwordLogins: 0,
  oauthLogins: 0
})

const cleanForm = reactive({
  days: 30
})

const formatTime = (time) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const getClientName = (clientId) => {
  const client = clientOptions.value.find(c => c.client_id === clientId)
  return client ? client.name : clientId
}

const loadLogs = async () => {
  try {
    loading.value = true
    
    const params = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      ...searchForm
    }
    
    // 添加时间范围参数
    if (searchForm.dateRange && searchForm.dateRange.length === 2) {
      params.start_time = searchForm.dateRange[0]
      params.end_time = searchForm.dateRange[1]
    }
    
    // 模拟API调用
    // const response = await logsApi.getLoginLogs(params)
    // logList.value = response.data.logs
    // pagination.total = response.data.total
    
    // 模拟数据
    logList.value = [
      {
        id: 1,
        user: { id: 1, username: 'admin', avatar: null },
        client_id: 'uams-web',
        ip: '192.168.1.100',
        user_agent: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
        login_type: 'password',
        created_at: new Date(Date.now() - 5 * 60 * 1000)
      },
      {
        id: 2,
        user: { id: 2, username: 'user001', avatar: null },
        client_id: 'mobile-app',
        ip: '192.168.1.101',
        user_agent: 'Mozilla/5.0 (iPhone; CPU iPhone OS 15_0 like Mac OS X)',
        login_type: 'oauth',
        created_at: new Date(Date.now() - 15 * 60 * 1000)
      },
      {
        id: 3,
        user: { id: 3, username: 'test_user', avatar: null },
        client_id: 'uams-web',
        ip: '192.168.1.102',
        user_agent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)',
        login_type: 'password',
        created_at: new Date(Date.now() - 30 * 60 * 1000)
      }
    ]
    pagination.total = 3
  } catch (error) {
    console.error('Load logs error:', error)
    ElMessage.error('加载日志失败')
  } finally {
    loading.value = false
  }
}

const loadStats = async () => {
  try {
    // 模拟统计数据
    stats.totalLogins = 12580
    stats.todayLogins = 156
    stats.passwordLogins = 120
    stats.oauthLogins = 36
  } catch (error) {
    console.error('Load stats error:', error)
  }
}

const loadClients = async () => {
  try {
    // const response = await clientApi.getClients()
    // clientOptions.value = response.data
    
    // 模拟数据
    clientOptions.value = [
      { id: 1, name: 'UAMS Web', client_id: 'uams-web' },
      { id: 2, name: 'Mobile App', client_id: 'mobile-app' }
    ]
  } catch (error) {
    console.error('Load clients error:', error)
  }
}

const handleSearch = () => {
  pagination.currentPage = 1
  loadLogs()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    username: '',
    client_id: '',
    login_type: '',
    dateRange: []
  })
  handleSearch()
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  loadLogs()
}

const handleCurrentChange = (page) => {
  pagination.currentPage = page
  loadLogs()
}

const viewDetails = (log) => {
  currentLog.value = log
  detailDialogVisible.value = true
}

const exportLogs = async () => {
  try {
    const params = { ...searchForm }
    if (searchForm.dateRange && searchForm.dateRange.length === 2) {
      params.start_time = searchForm.dateRange[0]
      params.end_time = searchForm.dateRange[1]
    }
    
    // await logsApi.exportLogs(params)
    ElMessage.success('日志导出成功')
  } catch (error) {
    console.error('Export logs error:', error)
    ElMessage.error('日志导出失败')
  }
}

const cleanLogs = () => {
  cleanDialogVisible.value = true
}

const confirmClean = async () => {
  try {
    await ElMessageBox.confirm(`确定要清理 ${cleanForm.days} 天前的日志吗？此操作不可恢复！`, '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    cleaning.value = true
    
    // await logsApi.cleanLogs(cleanForm.days)
    ElMessage.success('日志清理成功')
    
    cleanDialogVisible.value = false
    loadLogs()
    loadStats()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Clean logs error:', error)
      ElMessage.error('日志清理失败')
    }
  } finally {
    cleaning.value = false
  }
}

onMounted(() => {
  loadLogs()
  loadStats()
  loadClients()
})
</script>

<style lang="scss" scoped>
.login-logs {
  .search-card {
    margin-bottom: 20px;
  }
  
  .search-form {
    margin-bottom: 16px;
  }
  
  .action-bar {
    display: flex;
    gap: 12px;
    justify-content: flex-end;
  }
  
  .stats-row {
    margin-bottom: 20px;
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
    
    &.total {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    }
    
    &.today {
      background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
    }
    
    &.password {
      background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    }
    
    &.oauth {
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
  
  .table-card {
    .user-info {
      display: flex;
      align-items: center;
      gap: 8px;
      
      .username {
        font-size: 14px;
        color: var(--el-text-color-primary);
      }
    }
  }
  
  .pagination-container {
    margin-top: 20px;
    display: flex;
    justify-content: center;
  }
  
  .log-details {
    .el-descriptions {
      margin-top: 20px;
    }
  }
  
  .form-tip {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 4px;
  }
}

@media (max-width: 768px) {
  .search-form {
    .el-form-item {
      margin-bottom: 16px;
    }
  }
  
  .action-bar {
    justify-content: center;
    flex-wrap: wrap;
  }
  
  .stat-card {
    margin-bottom: 16px;
  }
}
</style>
