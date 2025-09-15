<template>
  <div class="profile-page">
    <el-row :gutter="20">
      <!-- 个人信息 -->
      <el-col :xs="24" :lg="8">
        <el-card class="profile-card">
          <template #header>
            <div class="card-header">
              <span class="card-title">个人信息</span>
            </div>
          </template>
          
          <div class="profile-info">
            <div class="avatar-section">
              <el-upload
                class="avatar-uploader"
                :show-file-list="false"
                :before-upload="beforeAvatarUpload"
                :http-request="uploadAvatar"
              >
                <el-avatar 
                  :size="100" 
                  :src="profileForm.avatar || '/static/img/default-avatar.png'"
                  class="profile-avatar"
                >
                  <el-icon><User /></el-icon>
                </el-avatar>
                <div class="avatar-overlay">
                  <el-icon><Camera /></el-icon>
                </div>
              </el-upload>
              <p class="avatar-tip">点击上传头像</p>
            </div>
            
            <div class="user-details">
              <h3 class="username">{{ profileForm.nickname || profileForm.username }}</h3>
              <p class="user-email">{{ profileForm.email }}</p>
              <div class="user-roles">
                <el-tag 
                  v-for="role in authStore.roles" 
                  :key="role.id"
                  size="small"
                  class="role-tag"
                >
                  {{ role.description || role.name }}
                </el-tag>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
      
      <!-- 编辑表单 -->
      <el-col :xs="24" :lg="16">
        <el-card class="edit-card">
          <template #header>
            <div class="card-header">
              <span class="card-title">编辑资料</span>
            </div>
          </template>
          
          <el-form
            ref="profileFormRef"
            :model="profileForm"
            :rules="profileRules"
            label-width="100px"
            class="profile-form"
          >
            <el-form-item label="用户名" prop="username">
              <el-input 
                v-model="profileForm.username" 
                disabled
                placeholder="用户名不可修改"
              />
            </el-form-item>
            
            <el-form-item label="昵称" prop="nickname">
              <el-input 
                v-model="profileForm.nickname" 
                placeholder="请输入昵称"
                maxlength="50"
                show-word-limit
              />
            </el-form-item>
            
            <el-form-item label="邮箱" prop="email">
              <el-input 
                v-model="profileForm.email" 
                placeholder="请输入邮箱地址"
                type="email"
              />
            </el-form-item>
            
            <el-form-item label="手机号" prop="phone">
              <el-input 
                v-model="profileForm.phone" 
                placeholder="请输入手机号"
                maxlength="11"
              />
            </el-form-item>
            
            <el-form-item>
              <el-button 
                type="primary" 
                :loading="saving"
                @click="saveProfile"
              >
                保存修改
              </el-button>
              <el-button @click="resetForm">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
        
        <!-- 安全设置 -->
        <el-card class="security-card">
          <template #header>
            <div class="card-header">
              <span class="card-title">安全设置</span>
            </div>
          </template>
          
          <el-form
            ref="passwordFormRef"
            :model="passwordForm"
            :rules="passwordRules"
            label-width="100px"
            class="password-form"
          >
            <el-form-item label="当前密码" prop="currentPassword">
              <el-input 
                v-model="passwordForm.currentPassword" 
                type="password"
                placeholder="请输入当前密码"
                show-password
              />
            </el-form-item>
            
            <el-form-item label="新密码" prop="newPassword">
              <el-input 
                v-model="passwordForm.newPassword" 
                type="password"
                placeholder="请输入新密码"
                show-password
              />
            </el-form-item>
            
            <el-form-item label="确认密码" prop="confirmPassword">
              <el-input 
                v-model="passwordForm.confirmPassword" 
                type="password"
                placeholder="请再次输入新密码"
                show-password
              />
            </el-form-item>
            
            <el-form-item>
              <el-button 
                type="danger" 
                :loading="changingPassword"
                @click="changePassword"
              >
                修改密码
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { User, Camera } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { authApi } from '@/api/auth'

const authStore = useAuthStore()

const profileFormRef = ref()
const passwordFormRef = ref()
const saving = ref(false)
const changingPassword = ref(false)

const profileForm = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  avatar: ''
})

const passwordForm = reactive({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const validateConfirmPassword = (rule, value, callback) => {
  if (value !== passwordForm.newPassword) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const profileRules = {
  nickname: [
    { max: 50, message: '昵称长度不能超过 50 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  phone: [
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号', trigger: 'blur' }
  ]
}

const passwordRules = {
  currentPassword: [
    { required: true, message: '请输入当前密码', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于 6 个字符', trigger: 'blur' },
    { 
      pattern: /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/, 
      message: '密码必须包含大小写字母和数字', 
      trigger: 'blur' 
    }
  ],
  confirmPassword: [
    { required: true, message: '请确认新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

const loadProfile = async () => {
  try {
    const response = await authApi.getProfile()
    const userData = response.data
    
    Object.assign(profileForm, {
      username: userData.username,
      nickname: userData.nickname,
      email: userData.email,
      phone: userData.phone,
      avatar: userData.avatar
    })
  } catch (error) {
    console.error('Load profile error:', error)
    ElMessage.error('加载用户信息失败')
  }
}

const saveProfile = async () => {
  if (!profileFormRef.value) return
  
  try {
    const valid = await profileFormRef.value.validate()
    if (!valid) return
    
    saving.value = true
    
    await authApi.updateProfile({
      nickname: profileForm.nickname,
      email: profileForm.email,
      phone: profileForm.phone
    })
    
    // 更新store中的用户信息
    authStore.updateUserInfo({
      nickname: profileForm.nickname,
      email: profileForm.email,
      phone: profileForm.phone
    })
    
    ElMessage.success('保存成功')
  } catch (error) {
    console.error('Save profile error:', error)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const changePassword = async () => {
  if (!passwordFormRef.value) return
  
  try {
    const valid = await passwordFormRef.value.validate()
    if (!valid) return
    
    await ElMessageBox.confirm('确定要修改密码吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    changingPassword.value = true
    
    await authApi.changePassword({
      current_password: passwordForm.currentPassword,
      new_password: passwordForm.newPassword
    })
    
    ElMessage.success('密码修改成功')
    
    // 清空表单
    Object.assign(passwordForm, {
      currentPassword: '',
      newPassword: '',
      confirmPassword: ''
    })
    passwordFormRef.value?.resetFields()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Change password error:', error)
      ElMessage.error('密码修改失败')
    }
  } finally {
    changingPassword.value = false
  }
}

const resetForm = () => {
  loadProfile()
}

const beforeAvatarUpload = (file) => {
  const isJPG = file.type === 'image/jpeg' || file.type === 'image/png'
  const isLt2M = file.size / 1024 / 1024 < 2

  if (!isJPG) {
    ElMessage.error('头像图片只能是 JPG/PNG 格式!')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('头像图片大小不能超过 2MB!')
    return false
  }
  return true
}

const uploadAvatar = async (options) => {
  try {
    // 这里应该调用文件上传API
    // 暂时模拟上传成功
    const avatarUrl = URL.createObjectURL(options.file)
    profileForm.avatar = avatarUrl
    
    // 更新store中的用户信息
    authStore.updateUserInfo({ avatar: avatarUrl })
    
    ElMessage.success('头像上传成功')
  } catch (error) {
    console.error('Upload avatar error:', error)
    ElMessage.error('头像上传失败')
  }
}

onMounted(() => {
  loadProfile()
})
</script>

<style lang="scss" scoped>
.profile-page {
  .profile-card {
    margin-bottom: 20px;
  }
}

.profile-info {
  text-align: center;
}

.avatar-section {
  margin-bottom: 20px;
}

.avatar-uploader {
  position: relative;
  display: inline-block;
  
  .profile-avatar {
    border: 2px solid var(--el-border-color-light);
    transition: border-color 0.3s ease;
  }
  
  .avatar-overlay {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transition: opacity 0.3s ease;
    cursor: pointer;
    
    .el-icon {
      color: white;
      font-size: 20px;
    }
  }
  
  &:hover .avatar-overlay {
    opacity: 1;
  }
}

.avatar-tip {
  margin-top: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.user-details {
  .username {
    font-size: 18px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin: 0 0 8px;
  }
  
  .user-email {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    margin: 0 0 16px;
  }
  
  .user-roles {
    display: flex;
    gap: 8px;
    justify-content: center;
    flex-wrap: wrap;
  }
}

.role-tag {
  margin: 0;
}

.profile-form,
.password-form {
  max-width: 500px;
}

.card-header {
  .card-title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
}

@media (max-width: 768px) {
  .profile-form,
  .password-form {
    max-width: 100%;
  }
  
  .user-roles {
    justify-content: center;
  }
}
</style>
