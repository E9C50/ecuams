import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import Cookies from 'js-cookie'
import { authApi } from '@/api/auth'
import { ElMessage } from 'element-plus'

export const useAuthStore = defineStore('auth', () => {
  // 状态
  const token = ref(Cookies.get('access_token') || '')
  const refreshToken = ref(Cookies.get('refresh_token') || '')
  const user = ref(null)
  const permissions = ref([])
  const roles = ref([])

  // 计算属性
  const isAuthenticated = computed(() => !!token.value)
  const userInfo = computed(() => user.value)

  // 检查认证状态
  const checkAuth = async () => {
    if (!token.value) return false
    
    try {
      const response = await authApi.getProfile()
      console.log('User profile:', response.data)
      user.value = response.data
      permissions.value = response.data.permissions || []
      roles.value = response.data.roles || []
      return true
    } catch (error) {
      // Token无效，清除认证信息
      logout()
      return false
    }
  }

  // 登录
  const login = async (credentials) => {
    try {
      const response = await authApi.login(credentials)
      const { access_token, refresh_token } = response.data
      
      // 保存token
      token.value = access_token
      refreshToken.value = refresh_token
      Cookies.set('access_token', access_token, { expires: 1 })
      Cookies.set('refresh_token', refresh_token, { expires: 7 })
      
      // 获取用户信息
      await checkAuth()
      
      ElMessage.success('登录成功')
      return true
    } catch (error) {
      ElMessage.error(error.response?.data?.error || '登录失败')
      return false
    }
  }

  // 注册
  const register = async (userData) => {
    try {
      await authApi.register(userData)
      ElMessage.success('注册成功，请登录')
      return true
    } catch (error) {
      ElMessage.error(error.response?.data?.error || '注册失败')
      return false
    }
  }

  // 登出
  const logout = async () => {
    try {
      if (token.value) {
        await authApi.logout()
      }
    } catch (error) {
      console.error('Logout error:', error)
    } finally {
      // 清除所有认证信息
      token.value = ''
      refreshToken.value = ''
      user.value = null
      permissions.value = []
      roles.value = []
      Cookies.remove('access_token')
      Cookies.remove('refresh_token')
    }
  }

  // 刷新token
  const refreshAccessToken = async () => {
    if (!refreshToken.value) return false
    
    try {
      const response = await authApi.refreshToken(refreshToken.value)
      const { access_token, refresh_token } = response.data
      
      token.value = access_token
      refreshToken.value = refresh_token
      Cookies.set('access_token', access_token, { expires: 1 })
      Cookies.set('refresh_token', refresh_token, { expires: 7 })
      
      return true
    } catch (error) {
      logout()
      return false
    }
  }

  // 检查权限
  const hasPermission = (permission) => {
    if (!permissions.value) return false
    return permissions.value.includes(permission)
  }

  // 检查角色
  const hasRole = (roleName) => {
    if (!roles.value) return false
    return roles.value.some(role => role.name === roleName)
  }

  // 更新用户信息
  const updateUserInfo = (userData) => {
    user.value = { ...user.value, ...userData }
  }

  return {
    // 状态
    token,
    refreshToken,
    user,
    permissions,
    roles,
    // 计算属性
    isAuthenticated,
    userInfo,
    // 方法
    checkAuth,
    login,
    register,
    logout,
    refreshAccessToken,
    hasPermission,
    hasRole,
    updateUserInfo
  }
})
