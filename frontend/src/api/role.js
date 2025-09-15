import request from './request'

export const roleApi = {
  // 获取角色列表
  getRoles(params) {
    return request.get('/roles', { params })
  },

  // 获取角色详情
  getRole(id) {
    return request.get(`/roles/${id}`)
  },

  // 创建角色
  createRole(data) {
    return request.post('/roles', data)
  },

  // 更新角色
  updateRole(id, data) {
    return request.put(`/roles/${id}`, data)
  },

  // 删除角色
  deleteRole(id) {
    return request.delete(`/roles/${id}`)
  },

  // 获取权限列表
  getPermissions() {
    return request.get('/permissions')
  },

  // 分配权限
  assignPermissions(id, permissionIds) {
    return request.post(`/roles/${id}/permissions`, { permission_ids: permissionIds })
  },

  // 获取角色权限
  getRolePermissions(id) {
    return request.get(`/roles/${id}/permissions`)
  }
}
