import request from './request'

export const logsApi = {
  // 获取登录日志
  getLoginLogs(params) {
    return request.get('/logs/login', { params })
  },

  // 获取操作日志
  getOperationLogs(params) {
    return request.get('/logs/operation', { params })
  },

  // 导出日志
  exportLogs(params) {
    return request.get('/logs/export', { 
      params,
      responseType: 'blob'
    })
  },

  // 清理日志
  cleanLogs(days) {
    return request.delete('/logs/clean', { data: { days } })
  }
}
