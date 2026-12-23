// pages/notice/notice.js
const { getList } = require('../../api/announcement')

Page({
  data: { list: [], loading: true },

  async onLoad() {
    try {
      const data = await getList()
      this.setData({ list: data.list || [] })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  },

  openDetail(e) {
    const id = e.currentTarget.dataset.id
    wx.navigateTo({ url: '/pages/notice/detail?id=' + id })
  }
})
