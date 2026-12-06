// utils/request.js
// 统一请求封装，沿用后端约定：GET /api/xxx 返回 { code, message, data }
// 真实部署时把 BASE_URL 换成公网 HTTPS 域名，或者保持 localhost + 关掉微信开发者工具域名校验

const BASE_URL = 'http://localhost:3000'

function request(url, options = {}) {
  const { method = 'GET', data = {} } = options

  return new Promise((resolve, reject) => {
    wx.request({
      url: BASE_URL + '/api' + url,
      method,
      data,
      header: {
        'Content-Type': 'application/json',
        Authorization: wx.getStorageSync('token')
          ? 'Bearer ' + wx.getStorageSync('token')
          : ''
      },
      success(res) {
        const body = res.data
        if (res.statusCode === 200 && body && body.code === 0) {
          resolve(body.data)
        } else if (res.statusCode === 401) {
          wx.removeStorageSync('token')
          wx.redirectTo({ url: '/pages/login/login' })
          reject(body)
        } else {
          wx.showToast({
            title: (body && body.message) || '请求失败',
            icon: 'none'
          })
          reject(body)
        }
      },
      fail(err) {
        wx.showToast({ title: '网络异常', icon: 'none' })
        reject(err)
      }
    })
  })
}

module.exports = { request, BASE_URL }
