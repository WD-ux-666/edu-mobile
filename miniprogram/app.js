// app.js
App({
  onLaunch() {
    // 可选：检查登录态
    const token = wx.getStorageSync('token')
    if (!token) {
      // 未登录时不强制跳转，登录页自己处理
    }
  },

  globalData: {
    userInfo: null,
    baseUrl: 'http://localhost:3000'
  }
})
