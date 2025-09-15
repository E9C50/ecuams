import request from './request'

export const clientApi = {
  // 获取客户端列表
  getClients(params) {
    return request.get('/clients', { params })
  },

  // 获取客户端详情
  getClient(id) {
    return request.get(`/clients/${id}`)
  },

  // 创建客户端
  createClient(data) {
    return request.post('/clients', data)
  },

  // 更新客户端
  updateClient(id, data) {
    return request.put(`/clients/${id}`, data)
  },

  // 删除客户端
  deleteClient(id) {
    return request.delete(`/clients/${id}`)
  },

  // 批量删除客户端
  batchDeleteClients(ids) {
    return request.delete('/clients/batch', { data: { ids } })
  },

  // 启用/禁用客户端
  toggleClientStatus(id, status) {
    return request.put(`/clients/${id}/status`, { status })
  },

  // 重置客户端密钥
  resetClientSecret(id) {
    return request.post(`/clients/${id}/reset-secret`)
  }
}
