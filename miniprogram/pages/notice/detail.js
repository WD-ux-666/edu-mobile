// pages/notice/detail.js
const { getDetail } = require('../../api/announcement')

Page({
  data: { detail: null, loading: true },

  async onLoad(options) {
    try {
      const detail = await getDetail(options.id)
      this.setData({ detail })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  }
})
