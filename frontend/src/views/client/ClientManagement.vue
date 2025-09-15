<template>
  <div class="client-management">
    <!-- 搜索和操作栏 -->
    <el-card class="search-card">
      <el-form :model="searchForm" :inline="true" class="search-form">
        <el-form-item label="客户端名称">
          <el-input 
            v-model="searchForm.name" 
            placeholder="请输入客户端名称"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        
        <el-form-item label="客户端ID">
          <el-input 
            v-model="searchForm.client_id" 
            placeholder="请输入客户端ID"
            clearable
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        
        <el-form-item label="状态">
          <el-select 
            v-model="searchForm.status" 
            placeholder="请选择状态"
            clearable
          >
            <el-option label="正常" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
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
          type="primary" 
          @click="showCreateDialog"
          v-if="authStore.hasPermission('client:manage')"
        >
          <el-icon><Plus /></el-icon>
          新增客户端
        </el-button>
        
        <el-button 
          type="danger" 
          :disabled="selectedClients.length === 0"
          @click="batchDelete"
          v-if="authStore.hasPermission('client:manage')"
        >
          <el-icon><Delete /></el-icon>
          批量删除
        </el-button>
      </div>
    </el-card>

    <!-- 客户端列表 -->
    <el-card class="table-card">
      <el-table
        v-loading="loading"
        :data="clientList"
        @selection-change="handleSelectionChange"
        stripe
        border
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="ID" width="80" />
        
        <el-table-column prop="name" label="客户端名称" min-width="150" />
        
        <el-table-column prop="client_id" label="客户端ID" min-width="150" />
        
        <el-table-column prop="redirect_uri" label="回调地址" min-width="200" />
        
        <el-table-column prop="description" label="描述" min-width="200" />
        
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="toggleClientStatus(row)"
              :disabled="!authStore.hasPermission('client:manage')"
            />
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="250" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="text" 
              @click="editClient(row)"
              v-if="authStore.hasPermission('client:manage')"
            >
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="viewClientSecret(row)"
              v-if="authStore.hasPermission('client:manage')"
            >
              查看密钥
            </el-button>
            <el-button 
              type="text" 
              @click="resetClientSecret(row)"
              v-if="authStore.hasPermission('client:manage')"
            >
              重置密钥
            </el-button>
            <el-button 
              type="text" 
              @click="deleteClient(row)"
              v-if="authStore.hasPermission('client:manage')"
              class="danger-text"
            >
              删除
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

    <!-- 创建/编辑客户端对话框 -->
    <el-dialog
      v-model="clientDialogVisible"
      :title="isEdit ? '编辑客户端' : '新增客户端'"
      width="600px"
      @close="resetClientForm"
    >
      <el-form
        ref="clientFormRef"
        :model="clientForm"
        :rules="clientRules"
        label-width="120px"
      >
        <el-form-item label="客户端名称" prop="name">
          <el-input 
            v-model="clientForm.name" 
            placeholder="请输入客户端名称"
          />
        </el-form-item>
        
        <el-form-item label="客户端ID" prop="client_id">
          <el-input 
            v-model="clientForm.client_id" 
            placeholder="请输入客户端ID"
            :disabled="isEdit"
          />
          <div class="form-tip">客户端ID用于标识客户端，创建后不可修改</div>
        </el-form-item>
        
        <el-form-item label="回调地址" prop="redirect_uri">
          <el-input 
            v-model="clientForm.redirect_uri" 
            placeholder="请输入回调地址"
          />
          <div class="form-tip">OAuth授权成功后的回调地址</div>
        </el-form-item>
        
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="clientForm.description" 
            type="textarea"
            :rows="3"
            placeholder="请输入客户端描述"
          />
        </el-form-item>
        
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="clientForm.status">
            <el-radio :label="1">正常</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="clientDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveClient">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 查看客户端密钥对话框 -->
    <el-dialog
      v-model="secretDialogVisible"
      title="客户端密钥"
      width="500px"
    >
      <div class="secret-info">
        <el-alert
          title="请妥善保管客户端密钥"
          type="warning"
          :closable="false"
          show-icon
        />
        
        <div class="secret-item">
          <label>客户端ID:</label>
          <div class="secret-value">
            <el-input 
              :value="currentClient?.client_id" 
              readonly
              class="secret-input"
            />
            <el-button 
              type="text" 
              @click="copyToClipboard(currentClient?.client_id)"
            >
              复制
            </el-button>
          </div>
        </div>
        
        <div class="secret-item">
          <label>客户端密钥:</label>
          <div class="secret-value">
            <el-input 
              :value="currentClient?.client_secret" 
              readonly
              type="password"
              class="secret-input"
            />
            <el-button 
              type="text" 
              @click="copyToClipboard(currentClient?.client_secret)"
            >
              复制
            </el-button>
          </div>
        </div>
      </div>
      
      <template #footer>
        <el-button @click="secretDialogVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Search,
  Refresh,
  Plus,
  Delete
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { clientApi } from '@/api/client'
import dayjs from 'dayjs'

const authStore = useAuthStore()

const loading = ref(false)
const saving = ref(false)
const clientDialogVisible = ref(false)
const secretDialogVisible = ref(false)
const isEdit = ref(false)
const clientList = ref([])
const selectedClients = ref([])
const currentClient = ref(null)

const searchForm = reactive({
  name: '',
  client_id: '',
  status: null
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

const clientForm = reactive({
  name: '',
  client_id: '',
  redirect_uri: '',
  description: '',
  status: 1
})

const clientFormRef = ref()

const clientRules = {
  name: [
    { required: true, message: '请输入客户端名称', trigger: 'blur' },
    { max: 100, message: '客户端名称长度不能超过100个字符', trigger: 'blur' }
  ],
  client_id: [
    { required: true, message: '请输入客户端ID', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_-]+$/, message: '客户端ID只能包含字母、数字、下划线和连字符', trigger: 'blur' }
  ],
  redirect_uri: [
    { required: true, message: '请输入回调地址', trigger: 'blur' },
    { type: 'url', message: '请输入正确的URL地址', trigger: 'blur' }
  ],
  description: [
    { max: 255, message: '描述长度不能超过255个字符', trigger: 'blur' }
  ]
}

const formatTime = (time) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const loadClients = async () => {
  try {
    loading.value = true
    
    const params = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      ...searchForm
    }
    
    // 模拟API调用
    // const response = await clientApi.getClients(params)
    // clientList.value = response.data.clients
    // pagination.total = response.data.total
    
    // 模拟数据
    clientList.value = [
      {
        id: 1,
        name: 'UAMS Web',
        client_id: 'uams-web',
        client_secret: 'uams-web-secret-123456',
        redirect_uri: 'http://localhost:8070/dashboard',
        description: 'UAMS Web客户端',
        status: 1,
        created_at: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000)
      },
      {
        id: 2,
        name: 'Mobile App',
        client_id: 'mobile-app',
        client_secret: 'mobile-app-secret-789012',
        redirect_uri: 'myapp://oauth/callback',
        description: '移动应用客户端',
        status: 1,
        created_at: new Date(Date.now() - 15 * 24 * 60 * 60 * 1000)
      }
    ]
    pagination.total = 2
  } catch (error) {
    console.error('Load clients error:', error)
    ElMessage.error('加载客户端列表失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.currentPage = 1
  loadClients()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    name: '',
    client_id: '',
    status: null
  })
  handleSearch()
}

const handleSelectionChange = (selection) => {
  selectedClients.value = selection
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  loadClients()
}

const handleCurrentChange = (page) => {
  pagination.currentPage = page
  loadClients()
}

const showCreateDialog = () => {
  isEdit.value = false
  clientDialogVisible.value = true
}

const editClient = (client) => {
  isEdit.value = true
  currentClient.value = client
  Object.assign(clientForm, {
    name: client.name,
    client_id: client.client_id,
    redirect_uri: client.redirect_uri,
    description: client.description,
    status: client.status
  })
  clientDialogVisible.value = true
}

const saveClient = async () => {
  if (!clientFormRef.value) return
  
  try {
    const valid = await clientFormRef.value.validate()
    if (!valid) return
    
    saving.value = true
    
    if (isEdit.value) {
      // await clientApi.updateClient(currentClient.value.id, clientForm)
      ElMessage.success('客户端更新成功')
    } else {
      // await clientApi.createClient(clientForm)
      ElMessage.success('客户端创建成功')
    }
    
    clientDialogVisible.value = false
    loadClients()
  } catch (error) {
    console.error('Save client error:', error)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const resetClientForm = () => {
  Object.assign(clientForm, {
    name: '',
    client_id: '',
    redirect_uri: '',
    description: '',
    status: 1
  })
  clientFormRef.value?.resetFields()
}

const viewClientSecret = (client) => {
  currentClient.value = client
  secretDialogVisible.value = true
}

const resetClientSecret = async (client) => {
  try {
    await ElMessageBox.confirm(`确定要重置客户端 "${client.name}" 的密钥吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // await clientApi.resetClientSecret(client.id)
    ElMessage.success('密钥重置成功')
    loadClients()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Reset secret error:', error)
      ElMessage.error('密钥重置失败')
    }
  }
}

const toggleClientStatus = async (client) => {
  try {
    // await clientApi.toggleClientStatus(client.id, client.status)
    ElMessage.success('状态更新成功')
  } catch (error) {
    console.error('Toggle status error:', error)
    ElMessage.error('状态更新失败')
    // 恢复原状态
    client.status = client.status === 1 ? 0 : 1
  }
}

const deleteClient = async (client) => {
  try {
    await ElMessageBox.confirm(`确定要删除客户端 "${client.name}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // await clientApi.deleteClient(client.id)
    ElMessage.success('客户端删除成功')
    loadClients()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Delete client error:', error)
      ElMessage.error('客户端删除失败')
    }
  }
}

const batchDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedClients.value.length} 个客户端吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    const ids = selectedClients.value.map(client => client.id)
    // await clientApi.batchDeleteClients(ids)
    ElMessage.success('批量删除成功')
    loadClients()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Batch delete error:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

const copyToClipboard = async (text) => {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制到剪贴板')
  } catch (error) {
    console.error('Copy error:', error)
    ElMessage.error('复制失败')
  }
}

onMounted(() => {
  loadClients()
})
</script>

<style lang="scss" scoped>
.client-management {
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
  
  .table-card {
    .danger-text {
      color: var(--el-color-danger);
    }
  }
  
  .pagination-container {
    margin-top: 20px;
    display: flex;
    justify-content: center;
  }
  
  .form-tip {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 4px;
  }
  
  .secret-info {
    .secret-item {
      margin: 20px 0;
      
      label {
        display: block;
        margin-bottom: 8px;
        font-weight: 500;
        color: var(--el-text-color-primary);
      }
      
      .secret-value {
        display: flex;
        gap: 8px;
        
        .secret-input {
          flex: 1;
        }
      }
    }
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
}
</style>
