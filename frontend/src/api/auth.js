import request from './request'

export const authApi = {
  // 用户登录
  login(data) {
    return request.post('/auth/login', data)
  },

  // 用户注册
  register(data) {
    return request.post('/auth/register', data)
  },

  // 用户登出
  logout() {
    return request.post('/auth/logout')
  },

  // 刷新token
  refreshToken(refreshToken) {
    return request.post('/auth/refresh', { refresh_token: refreshToken })
  },

  // 获取用户资料
  getProfile() {
    return request.get('/users/profile')
  },

  // 更新用户资料
  updateProfile(data) {
    return request.put('/users/profile', data)
  },

  // 修改密码
  changePassword(data) {
    return request.post('/users/change-password', data)
  },

  // 忘记密码
  forgotPassword(email) {
    return request.post('/auth/forgot-password', { email })
  },

  // 重置密码
  resetPassword(data) {
    return request.post('/auth/reset-password', data)
  },

  // 第三方登录
  oauthLogin(provider) {
    return request.get(`/auth/oauth/${provider}`)
  },

  // 第三方登录回调
  oauthCallback(provider, code, state) {
    return request.get(`/auth/oauth/${provider}/callback`, {
      params: { code, state }
    })
  }
}
