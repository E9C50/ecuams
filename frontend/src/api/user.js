import request from './request'

export const userApi = {
  // 获取用户列表
  getUsers(params) {
    return request.get('/users', { params })
  },

  // 获取用户详情
  getUser(id) {
    return request.get(`/users/${id}`)
  },

  // 创建用户
  createUser(data) {
    return request.post('/users', data)
  },

  // 更新用户
  updateUser(id, data) {
    return request.put(`/users/${id}`, data)
  },

  // 删除用户
  deleteUser(id) {
    return request.delete(`/users/${id}`)
  },

  // 批量删除用户
  batchDeleteUsers(ids) {
    return request.delete('/users/batch', { data: { ids } })
  },

  // 重置用户密码
  resetUserPassword(id, password) {
    return request.post(`/users/${id}/reset-password`, { password })
  },

  // 启用/禁用用户
  toggleUserStatus(id, status) {
    return request.put(`/users/${id}/status`, { status })
  },

  // 分配角色
  assignRoles(id, roleIds) {
    return request.post(`/users/${id}/roles`, { role_ids: roleIds })
  }
}
