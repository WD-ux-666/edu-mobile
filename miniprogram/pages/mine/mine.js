// pages/mine/mine.js
const { getProfile } = require('../../api/user')

Page({
  data: { user: null },

  async onShow() {
    // 先用本地缓存渲染，避免页面闪一下“未登录”
    const cached = wx.getStorageSync('user') || null
    this.setData({ user: cached })

    // 没有 token 就不请求，避免触发 401 跳登录页
    if (!wx.getStorageSync('token')) return

    try {
      const profile = await getProfile()
      wx.setStorageSync('user', profile)
      this.setData({ user: profile })
    } catch (_e) {
      // request.js 已处理 401 / toast
    }
  },

  onLogout() {
    wx.showModal({
      title: '提示',
      content: '确定退出登录？',
      success: (res) => {
        if (res.confirm) {
          wx.removeStorageSync('token')
          wx.removeStorageSync('user')
          wx.reLaunch({ url: '/pages/login/login' })
        }
      }
    })
  }
})
