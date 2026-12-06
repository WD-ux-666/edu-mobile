// pages/mine/mine.js
Page({
  data: { user: null },
  onShow() {
    this.setData({ user: wx.getStorageSync('user') || null })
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
