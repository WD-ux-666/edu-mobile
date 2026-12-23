// pages/score/score.js
const { getScores } = require('../../api/score')

Page({
  data: { list: [], loading: true },

  async onLoad() {
    try {
      const data = await getScores()
      this.setData({ list: data.list || [] })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  }
})
