<template>
  <div class="user-management">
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
        
        <el-form-item label="邮箱">
          <el-input 
            v-model="searchForm.email" 
            placeholder="请输入邮箱"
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
          v-if="authStore.hasPermission('user:write')"
        >
          <el-icon><Plus /></el-icon>
          新增用户
        </el-button>
        
        <el-button 
          type="danger" 
          :disabled="selectedUsers.length === 0"
          @click="batchDelete"
          v-if="authStore.hasPermission('user:write')"
        >
          <el-icon><Delete /></el-icon>
          批量删除
        </el-button>
      </div>
    </el-card>

    <!-- 用户列表 -->
    <el-card class="table-card">
      <el-table
        v-loading="loading"
        :data="userList"
        @selection-change="handleSelectionChange"
        stripe
        border
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="ID" width="80" />
        
        <el-table-column label="头像" width="80">
          <template #default="{ row }">
            <el-avatar 
              :size="32" 
              :src="row.avatar || '/static/img/default-avatar.png'"
            >
              <el-icon><User /></el-icon>
            </el-avatar>
          </template>
        </el-table-column>
        
        <el-table-column prop="username" label="用户名" min-width="120" />
        
        <el-table-column prop="nickname" label="昵称" min-width="120" />
        
        <el-table-column prop="email" label="邮箱" min-width="180" />
        
        <el-table-column prop="phone" label="手机号" min-width="120" />
        
        <el-table-column label="角色" min-width="150">
          <template #default="{ row }">
            <el-tag 
              v-for="role in row.roles" 
              :key="role.id"
              size="small"
              class="role-tag"
            >
              {{ role.description || role.name }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="toggleUserStatus(row)"
              :disabled="!authStore.hasPermission('user:write')"
            />
          </template>
        </el-table-column>
        
        <el-table-column prop="last_login_at" label="最后登录" width="160">
          <template #default="{ row }">
            {{ formatTime(row.last_login_at) }}
          </template>
        </el-table-column>
        
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="text" 
              @click="editUser(row)"
              v-if="authStore.hasPermission('user:write')"
            >
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="assignRoles(row)"
              v-if="authStore.hasPermission('role:manage')"
            >
              分配角色
            </el-button>
            <el-button 
              type="text" 
              @click="resetPassword(row)"
              v-if="authStore.hasPermission('user:write')"
            >
              重置密码
            </el-button>
            <el-button 
              type="text" 
              @click="deleteUser(row)"
              v-if="authStore.hasPermission('user:write')"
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

    <!-- 创建/编辑用户对话框 -->
    <el-dialog
      v-model="userDialogVisible"
      :title="isEdit ? '编辑用户' : '新增用户'"
      width="600px"
      @close="resetUserForm"
    >
      <el-form
        ref="userFormRef"
        :model="userForm"
        :rules="userRules"
        label-width="100px"
      >
        <el-form-item label="用户名" prop="username">
          <el-input 
            v-model="userForm.username" 
            placeholder="请输入用户名"
            :disabled="isEdit"
          />
        </el-form-item>
        
        <el-form-item label="昵称" prop="nickname">
          <el-input 
            v-model="userForm.nickname" 
            placeholder="请输入昵称"
          />
        </el-form-item>
        
        <el-form-item label="邮箱" prop="email">
          <el-input 
            v-model="userForm.email" 
            placeholder="请输入邮箱地址"
            type="email"
          />
        </el-form-item>
        
        <el-form-item label="手机号" prop="phone">
          <el-input 
            v-model="userForm.phone" 
            placeholder="请输入手机号"
            maxlength="11"
          />
        </el-form-item>
        
        <el-form-item label="密码" prop="password" v-if="!isEdit">
          <el-input 
            v-model="userForm.password" 
            type="password"
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>
        
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="userForm.status">
            <el-radio :label="1">正常</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="userDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveUser">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 分配角色对话框 -->
    <el-dialog
      v-model="roleDialogVisible"
      title="分配角色"
      width="500px"
    >
      <el-checkbox-group v-model="selectedRoleIds">
        <el-checkbox 
          v-for="role in allRoles" 
          :key="role.id"
          :label="role.id"
        >
          {{ role.description || role.name }}
        </el-checkbox>
      </el-checkbox-group>
      
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="assigningRoles" @click="saveRoles">
          确定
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
  Plus,
  Delete,
  User
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { userApi } from '@/api/user'
import { roleApi } from '@/api/role'
import dayjs from 'dayjs'

const authStore = useAuthStore()

const loading = ref(false)
const saving = ref(false)
const assigningRoles = ref(false)
const userDialogVisible = ref(false)
const roleDialogVisible = ref(false)
const isEdit = ref(false)
const userList = ref([])
const allRoles = ref([])
const selectedUsers = ref([])
const selectedRoleIds = ref([])
const currentUser = ref(null)

const searchForm = reactive({
  username: '',
  email: '',
  status: null
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

const userForm = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  password: '',
  status: 1
})

const userFormRef = ref()

const userRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度在 3 到 50 个字符', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_]+$/, message: '用户名只能包含字母、数字和下划线', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于 6 个字符', trigger: 'blur' }
  ]
}

const formatTime = (time) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const loadUsers = async () => {
  try {
    loading.value = true
    
    const params = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      ...searchForm
    }
    
    // 模拟API调用
    // const response = await userApi.getUsers(params)
    // userList.value = response.data.users
    // pagination.total = response.data.total
    
    // 模拟数据
    userList.value = [
      {
        id: 1,
        username: 'admin',
        nickname: '管理员',
        email: 'admin@example.com',
        phone: '13800138000',
        avatar: null,
        status: 1,
        roles: [{ id: 1, name: 'admin', description: '系统管理员' }],
        last_login_at: new Date(Date.now() - 2 * 60 * 60 * 1000),
        created_at: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000)
      },
      {
        id: 2,
        username: 'user001',
        nickname: '普通用户',
        email: 'user001@example.com',
        phone: '13800138001',
        avatar: null,
        status: 1,
        roles: [{ id: 2, name: 'user', description: '普通用户' }],
        last_login_at: new Date(Date.now() - 1 * 60 * 60 * 1000),
        created_at: new Date(Date.now() - 15 * 24 * 60 * 60 * 1000)
      }
    ]
    pagination.total = 2
  } catch (error) {
    console.error('Load users error:', error)
    ElMessage.error('加载用户列表失败')
  } finally {
    loading.value = false
  }
}

const loadRoles = async () => {
  try {
    // const response = await roleApi.getRoles()
    // allRoles.value = response.data
    
    // 模拟数据
    allRoles.value = [
      { id: 1, name: 'admin', description: '系统管理员' },
      { id: 2, name: 'user', description: '普通用户' }
    ]
  } catch (error) {
    console.error('Load roles error:', error)
    ElMessage.error('加载角色列表失败')
  }
}

const handleSearch = () => {
  pagination.currentPage = 1
  loadUsers()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    username: '',
    email: '',
    status: null
  })
  handleSearch()
}

const handleSelectionChange = (selection) => {
  selectedUsers.value = selection
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  loadUsers()
}

const handleCurrentChange = (page) => {
  pagination.currentPage = page
  loadUsers()
}

const showCreateDialog = () => {
  isEdit.value = false
  userDialogVisible.value = true
}

const editUser = (user) => {
  isEdit.value = true
  currentUser.value = user
  Object.assign(userForm, {
    username: user.username,
    nickname: user.nickname,
    email: user.email,
    phone: user.phone,
    status: user.status
  })
  userDialogVisible.value = true
}

const saveUser = async () => {
  if (!userFormRef.value) return
  
  try {
    const valid = await userFormRef.value.validate()
    if (!valid) return
    
    saving.value = true
    
    if (isEdit.value) {
      // await userApi.updateUser(currentUser.value.id, userForm)
      ElMessage.success('用户更新成功')
    } else {
      // await userApi.createUser(userForm)
      ElMessage.success('用户创建成功')
    }
    
    userDialogVisible.value = false
    loadUsers()
  } catch (error) {
    console.error('Save user error:', error)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const resetUserForm = () => {
  Object.assign(userForm, {
    username: '',
    nickname: '',
    email: '',
    phone: '',
    password: '',
    status: 1
  })
  userFormRef.value?.resetFields()
}

const assignRoles = (user) => {
  currentUser.value = user
  selectedRoleIds.value = user.roles.map(role => role.id)
  roleDialogVisible.value = true
}

const saveRoles = async () => {
  try {
    assigningRoles.value = true
    
    // await userApi.assignRoles(currentUser.value.id, selectedRoleIds.value)
    ElMessage.success('角色分配成功')
    
    roleDialogVisible.value = false
    loadUsers()
  } catch (error) {
    console.error('Assign roles error:', error)
    ElMessage.error('角色分配失败')
  } finally {
    assigningRoles.value = false
  }
}

const toggleUserStatus = async (user) => {
  try {
    // await userApi.toggleUserStatus(user.id, user.status)
    ElMessage.success('状态更新成功')
  } catch (error) {
    console.error('Toggle status error:', error)
    ElMessage.error('状态更新失败')
    // 恢复原状态
    user.status = user.status === 1 ? 0 : 1
  }
}

const resetPassword = async (user) => {
  try {
    await ElMessageBox.prompt('请输入新密码', '重置密码', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputType: 'password',
      inputValidator: (value) => {
        if (!value) return '请输入密码'
        if (value.length < 6) return '密码长度不能少于6个字符'
        return true
      }
    })
    
    // await userApi.resetUserPassword(user.id, value)
    ElMessage.success('密码重置成功')
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Reset password error:', error)
      ElMessage.error('密码重置失败')
    }
  }
}

const deleteUser = async (user) => {
  try {
    await ElMessageBox.confirm(`确定要删除用户 "${user.username}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // await userApi.deleteUser(user.id)
    ElMessage.success('用户删除成功')
    loadUsers()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Delete user error:', error)
      ElMessage.error('用户删除失败')
    }
  }
}

const batchDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedUsers.value.length} 个用户吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    const ids = selectedUsers.value.map(user => user.id)
    // await userApi.batchDeleteUsers(ids)
    ElMessage.success('批量删除成功')
    loadUsers()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Batch delete error:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

onMounted(() => {
  loadUsers()
  loadRoles()
})
</script>

<style lang="scss" scoped>
.user-management {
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
    .role-tag {
      margin-right: 4px;
      margin-bottom: 4px;
    }
    
    .danger-text {
      color: var(--el-color-danger);
    }
  }
  
  .pagination-container {
    margin-top: 20px;
    display: flex;
    justify-content: center;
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
