// pages/login/login.js
const { login } = require('../../api/auth')

Page({
  data: {
    username: '',
    password: '',
    loading: false
  },

  onInput(e) {
    this.setData({ [e.currentTarget.dataset.field]: e.detail.value })
  },

  async onLogin() {
    const { username, password } = this.data
    if (!username || !password) {
      return wx.showToast({ title: '请输入账号密码', icon: 'none' })
    }

    this.setData({ loading: true })
    try {
      const data = await login(username, password)
      wx.setStorageSync('token', data.token)
      wx.setStorageSync('user', data.user)
      wx.switchTab({ url: '/pages/index/index' })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  }
})
