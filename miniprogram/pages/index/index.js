// pages/index/index.js
Page({
  data: { user: null },
  onShow() {
    this.setData({ user: wx.getStorageSync('user') || null })
  },
  goNotice() {
    wx.navigateTo({ url: '/pages/notice/notice' })
  }
})
