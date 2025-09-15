<template>
  <div class="role-management">
    <!-- 搜索和操作栏 -->
    <el-card class="search-card">
      <el-form :model="searchForm" :inline="true" class="search-form">
        <el-form-item label="角色名称">
          <el-input 
            v-model="searchForm.name" 
            placeholder="请输入角色名称"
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
          v-if="authStore.hasPermission('role:manage')"
        >
          <el-icon><Plus /></el-icon>
          新增角色
        </el-button>
        
        <el-button 
          type="danger" 
          :disabled="selectedRoles.length === 0"
          @click="batchDelete"
          v-if="authStore.hasPermission('role:manage')"
        >
          <el-icon><Delete /></el-icon>
          批量删除
        </el-button>
      </div>
    </el-card>

    <!-- 角色列表 -->
    <el-card class="table-card">
      <el-table
        v-loading="loading"
        :data="roleList"
        @selection-change="handleSelectionChange"
        stripe
        border
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="ID" width="80" />
        
        <el-table-column prop="name" label="角色名称" min-width="120" />
        
        <el-table-column prop="description" label="描述" min-width="200" />
        
        <el-table-column label="权限数量" width="120">
          <template #default="{ row }">
            <el-tag type="info">{{ row.permissions?.length || 0 }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="用户数量" width="120">
          <template #default="{ row }">
            <el-tag type="success">{{ row.user_count || 0 }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="toggleRoleStatus(row)"
              :disabled="!authStore.hasPermission('role:manage')"
            />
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
              @click="editRole(row)"
              v-if="authStore.hasPermission('role:manage')"
            >
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="assignPermissions(row)"
              v-if="authStore.hasPermission('role:manage')"
            >
              分配权限
            </el-button>
            <el-button 
              type="text" 
              @click="deleteRole(row)"
              v-if="authStore.hasPermission('role:manage')"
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

    <!-- 创建/编辑角色对话框 -->
    <el-dialog
      v-model="roleDialogVisible"
      :title="isEdit ? '编辑角色' : '新增角色'"
      width="600px"
      @close="resetRoleForm"
    >
      <el-form
        ref="roleFormRef"
        :model="roleForm"
        :rules="roleRules"
        label-width="100px"
      >
        <el-form-item label="角色名称" prop="name">
          <el-input 
            v-model="roleForm.name" 
            placeholder="请输入角色名称"
          />
        </el-form-item>
        
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="roleForm.description" 
            type="textarea"
            :rows="3"
            placeholder="请输入角色描述"
          />
        </el-form-item>
        
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="roleForm.status">
            <el-radio :label="1">正常</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveRole">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 分配权限对话框 -->
    <el-dialog
      v-model="permissionDialogVisible"
      title="分配权限"
      width="800px"
    >
      <div class="permission-assignment">
        <div class="permission-groups">
          <div 
            v-for="group in permissionGroups" 
            :key="group.resource"
            class="permission-group"
          >
            <div class="group-header">
              <el-checkbox 
                :model-value="isGroupChecked(group)"
                :indeterminate="isGroupIndeterminate(group)"
                @change="toggleGroup(group, $event)"
              >
                {{ group.label }}
              </el-checkbox>
            </div>
            
            <div class="permission-items">
              <el-checkbox 
                v-for="permission in group.permissions" 
                :key="permission.id"
                :model-value="selectedPermissionIds.includes(permission.id)"
                @change="togglePermission(permission.id, $event)"
                class="permission-item"
              >
                {{ permission.description }}
              </el-checkbox>
            </div>
          </div>
        </div>
      </div>
      
      <template #footer>
        <el-button @click="permissionDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="assigningPermissions" @click="savePermissions">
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
  Delete
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { roleApi } from '@/api/role'
import dayjs from 'dayjs'

const authStore = useAuthStore()

const loading = ref(false)
const saving = ref(false)
const assigningPermissions = ref(false)
const roleDialogVisible = ref(false)
const permissionDialogVisible = ref(false)
const isEdit = ref(false)
const roleList = ref([])
const allPermissions = ref([])
const selectedRoles = ref([])
const selectedPermissionIds = ref([])
const currentRole = ref(null)

const searchForm = reactive({
  name: '',
  status: null
})

const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

const roleForm = reactive({
  name: '',
  description: '',
  status: 1
})

const roleFormRef = ref()

const roleRules = {
  name: [
    { required: true, message: '请输入角色名称', trigger: 'blur' },
    { max: 50, message: '角色名称长度不能超过50个字符', trigger: 'blur' },
    { pattern: /^[a-zA-Z0-9_-]+$/, message: '角色名称只能包含字母、数字、下划线和连字符', trigger: 'blur' }
  ],
  description: [
    { max: 255, message: '描述长度不能超过255个字符', trigger: 'blur' }
  ]
}

const permissionGroups = computed(() => {
  const groups = {}
  
  allPermissions.value.forEach(permission => {
    if (!groups[permission.resource]) {
      groups[permission.resource] = {
        resource: permission.resource,
        label: getResourceLabel(permission.resource),
        permissions: []
      }
    }
    groups[permission.resource].permissions.push(permission)
  })
  
  return Object.values(groups)
})

const getResourceLabel = (resource) => {
  const labels = {
    'user': '用户管理',
    'role': '角色管理',
    'client': '客户端管理',
    'system': '系统管理'
  }
  return labels[resource] || resource
}

const formatTime = (time) => {
  if (!time) return '-'
  return dayjs(time).format('YYYY-MM-DD HH:mm:ss')
}

const loadRoles = async () => {
  try {
    loading.value = true
    
    const params = {
      page: pagination.currentPage,
      page_size: pagination.pageSize,
      ...searchForm
    }
    
    // 模拟API调用
    // const response = await roleApi.getRoles(params)
    // roleList.value = response.data.roles
    // pagination.total = response.data.total
    
    // 模拟数据
    roleList.value = [
      {
        id: 1,
        name: 'admin',
        description: '系统管理员',
        status: 1,
        permissions: [
          { id: 1, name: 'user:read', description: '查看用户信息', resource: 'user' },
          { id: 2, name: 'user:write', description: '修改用户信息', resource: 'user' },
          { id: 3, name: 'role:manage', description: '管理角色', resource: 'role' },
          { id: 4, name: 'client:manage', description: '管理客户端', resource: 'client' },
          { id: 5, name: 'system:admin', description: '系统管理', resource: 'system' }
        ],
        user_count: 1,
        created_at: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000)
      },
      {
        id: 2,
        name: 'user',
        description: '普通用户',
        status: 1,
        permissions: [
          { id: 1, name: 'user:read', description: '查看用户信息', resource: 'user' }
        ],
        user_count: 1250,
        created_at: new Date(Date.now() - 30 * 24 * 60 * 60 * 1000)
      }
    ]
    pagination.total = 2
  } catch (error) {
    console.error('Load roles error:', error)
    ElMessage.error('加载角色列表失败')
  } finally {
    loading.value = false
  }
}

const loadPermissions = async () => {
  try {
    // const response = await roleApi.getPermissions()
    // allPermissions.value = response.data
    
    // 模拟数据
    allPermissions.value = [
      { id: 1, name: 'user:read', description: '查看用户信息', resource: 'user', action: 'read' },
      { id: 2, name: 'user:write', description: '修改用户信息', resource: 'user', action: 'write' },
      { id: 3, name: 'role:manage', description: '管理角色', resource: 'role', action: 'manage' },
      { id: 4, name: 'client:manage', description: '管理客户端', resource: 'client', action: 'manage' },
      { id: 5, name: 'system:admin', description: '系统管理', resource: 'system', action: 'admin' }
    ]
  } catch (error) {
    console.error('Load permissions error:', error)
    ElMessage.error('加载权限列表失败')
  }
}

const handleSearch = () => {
  pagination.currentPage = 1
  loadRoles()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    name: '',
    status: null
  })
  handleSearch()
}

const handleSelectionChange = (selection) => {
  selectedRoles.value = selection
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  loadRoles()
}

const handleCurrentChange = (page) => {
  pagination.currentPage = page
  loadRoles()
}

const showCreateDialog = () => {
  isEdit.value = false
  roleDialogVisible.value = true
}

const editRole = (role) => {
  isEdit.value = true
  currentRole.value = role
  Object.assign(roleForm, {
    name: role.name,
    description: role.description,
    status: role.status
  })
  roleDialogVisible.value = true
}

const saveRole = async () => {
  if (!roleFormRef.value) return
  
  try {
    const valid = await roleFormRef.value.validate()
    if (!valid) return
    
    saving.value = true
    
    if (isEdit.value) {
      // await roleApi.updateRole(currentRole.value.id, roleForm)
      ElMessage.success('角色更新成功')
    } else {
      // await roleApi.createRole(roleForm)
      ElMessage.success('角色创建成功')
    }
    
    roleDialogVisible.value = false
    loadRoles()
  } catch (error) {
    console.error('Save role error:', error)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const resetRoleForm = () => {
  Object.assign(roleForm, {
    name: '',
    description: '',
    status: 1
  })
  roleFormRef.value?.resetFields()
}

const assignPermissions = (role) => {
  currentRole.value = role
  selectedPermissionIds.value = role.permissions?.map(p => p.id) || []
  permissionDialogVisible.value = true
}

const isGroupChecked = (group) => {
  return group.permissions.every(permission => 
    selectedPermissionIds.value.includes(permission.id)
  )
}

const isGroupIndeterminate = (group) => {
  const checkedCount = group.permissions.filter(permission => 
    selectedPermissionIds.value.includes(permission.id)
  ).length
  return checkedCount > 0 && checkedCount < group.permissions.length
}

const toggleGroup = (group, checked) => {
  if (checked) {
    // 选中组内所有权限
    group.permissions.forEach(permission => {
      if (!selectedPermissionIds.value.includes(permission.id)) {
        selectedPermissionIds.value.push(permission.id)
      }
    })
  } else {
    // 取消选中组内所有权限
    group.permissions.forEach(permission => {
      const index = selectedPermissionIds.value.indexOf(permission.id)
      if (index > -1) {
        selectedPermissionIds.value.splice(index, 1)
      }
    })
  }
}

const togglePermission = (permissionId, checked) => {
  if (checked) {
    if (!selectedPermissionIds.value.includes(permissionId)) {
      selectedPermissionIds.value.push(permissionId)
    }
  } else {
    const index = selectedPermissionIds.value.indexOf(permissionId)
    if (index > -1) {
      selectedPermissionIds.value.splice(index, 1)
    }
  }
}

const savePermissions = async () => {
  try {
    assigningPermissions.value = true
    
    // await roleApi.assignPermissions(currentRole.value.id, selectedPermissionIds.value)
    ElMessage.success('权限分配成功')
    
    permissionDialogVisible.value = false
    loadRoles()
  } catch (error) {
    console.error('Assign permissions error:', error)
    ElMessage.error('权限分配失败')
  } finally {
    assigningPermissions.value = false
  }
}

const toggleRoleStatus = async (role) => {
  try {
    // await roleApi.toggleRoleStatus(role.id, role.status)
    ElMessage.success('状态更新成功')
  } catch (error) {
    console.error('Toggle status error:', error)
    ElMessage.error('状态更新失败')
    // 恢复原状态
    role.status = role.status === 1 ? 0 : 1
  }
}

const deleteRole = async (role) => {
  try {
    await ElMessageBox.confirm(`确定要删除角色 "${role.name}" 吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    // await roleApi.deleteRole(role.id)
    ElMessage.success('角色删除成功')
    loadRoles()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Delete role error:', error)
      ElMessage.error('角色删除失败')
    }
  }
}

const batchDelete = async () => {
  try {
    await ElMessageBox.confirm(`确定要删除选中的 ${selectedRoles.value.length} 个角色吗？`, '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    const ids = selectedRoles.value.map(role => role.id)
    // await roleApi.batchDeleteRoles(ids)
    ElMessage.success('批量删除成功')
    loadRoles()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Batch delete error:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

onMounted(() => {
  loadRoles()
  loadPermissions()
})
</script>

<style lang="scss" scoped>
.role-management {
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
  
  .permission-assignment {
    max-height: 400px;
    overflow-y: auto;
  }
  
  .permission-groups {
    .permission-group {
      margin-bottom: 20px;
      border: 1px solid var(--el-border-color-light);
      border-radius: 8px;
      overflow: hidden;
      
      .group-header {
        background: var(--el-fill-color-light);
        padding: 12px 16px;
        border-bottom: 1px solid var(--el-border-color-light);
        
        .el-checkbox {
          font-weight: 600;
          color: var(--el-text-color-primary);
        }
      }
      
      .permission-items {
        padding: 16px;
        
        .permission-item {
          display: block;
          margin-bottom: 8px;
          
          &:last-child {
            margin-bottom: 0;
          }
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
