// pages/schedule/schedule.js
const { getSchedule } = require('../../api/schedule')

Page({
  data: {
    weeks: Array.from({ length: 16 }, (_, i) => i + 1),
    currentWeek: 1,
    courses: [],
    loading: true
  },

  async onLoad() {
    await this.loadSchedule(this.data.currentWeek)
  },

  async loadSchedule(week) {
    this.setData({ loading: true })
    try {
      const data = await getSchedule(week)
      this.setData({ courses: data.courses || [] })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  },

  getCourse(day, period) {
    const c = this.data.courses.find(
      c => c[0] === day && period >= c[1] && period <= c[2]
    )
    return c ? c[3] : ''
  },

  onWeek(e) {
    const week = Number(e.detail.value) + 1
    this.setData({ currentWeek: week })
    this.loadSchedule(week)
  }
})
