<template>
  <div class="oauth-callback-container">
    <div class="callback-card">
      <div class="callback-header">
        <el-icon size="48" color="#409eff">
          <Loading v-if="loading" />
          <SuccessFilled v-else-if="success" />
          <WarningFilled v-else />
        </el-icon>
        <h2>{{ statusText }}</h2>
        <p>{{ statusMessage }}</p>
      </div>
      
      <div class="callback-actions" v-if="!loading">
        <el-button 
          type="primary" 
          @click="redirectToDashboard"
          v-if="success"
        >
          进入控制台
        </el-button>
        <el-button 
          @click="redirectToLogin"
          v-else
        >
          返回登录
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Loading, SuccessFilled, WarningFilled } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const loading = ref(true)
const success = ref(false)
const statusText = ref('处理中...')
const statusMessage = ref('正在处理第三方登录回调')

onMounted(async () => {
  try {
    const { code, state, error } = route.query
    
    if (error) {
      throw new Error(`第三方登录失败: ${error}`)
    }
    
    if (!code) {
      throw new Error('缺少授权码')
    }
    
    // 这里应该调用后端API处理OAuth回调
    // 由于当前后端OAuth回调返回的是JSON而不是重定向，我们需要调整
    // 暂时模拟处理过程
    await new Promise(resolve => setTimeout(resolve, 2000))
    
    // 模拟成功登录
    success.value = true
    statusText.value = '登录成功'
    statusMessage.value = '欢迎使用UAMS统一认证系统'
    
    // 自动跳转到仪表板
    setTimeout(() => {
      router.push('/dashboard')
    }, 2000)
    
  } catch (error) {
    console.error('OAuth callback error:', error)
    success.value = false
    statusText.value = '登录失败'
    statusMessage.value = error.message || '第三方登录处理失败'
    ElMessage.error(statusMessage.value)
  } finally {
    loading.value = false
  }
})

const redirectToDashboard = () => {
  router.push('/dashboard')
}

const redirectToLogin = () => {
  router.push('/login')
}
</script>

<style lang="scss" scoped>
.oauth-callback-container {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
}

.callback-card {
  width: 100%;
  max-width: 400px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  padding: 40px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  text-align: center;
  animation: slideUp 0.6s ease-out;
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.callback-header {
  margin-bottom: 30px;
  
  h2 {
    font-size: 24px;
    font-weight: 600;
    color: #2d3748;
    margin: 20px 0 10px;
  }
  
  p {
    color: #718096;
    font-size: 14px;
    line-height: 1.5;
  }
}

.callback-actions {
  .el-button {
    min-width: 120px;
    height: 40px;
  }
}

@media (max-width: 480px) {
  .oauth-callback-container {
    padding: 10px;
  }
  
  .callback-card {
    padding: 30px 20px;
  }
}
</style>
