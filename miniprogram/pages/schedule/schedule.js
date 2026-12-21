// pages/schedule/schedule.js
const { getSchedule } = require('../../api/schedule')

Page({
  data: {
    weeks: Array.from({ length: 16 }, (_, i) => i + 1),
    // 后端接口默认也是第 15 周，且 seed 数据只覆盖 14、15 周
    currentWeek: 15,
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
      // 后端返回 { week, list }，list 是对象数组
      this.setData({ courses: data.list || [] })
    } catch (_e) {
      // request.js 已弹 toast
    } finally {
      this.setData({ loading: false })
    }
  },

  // 查某天某节是否有课，返回课程名（没有课返回 ''）
  getCourse(day, period) {
    const c = this.data.courses.find(
      c => c.day_of_week === day && period >= c.start_period && period <= c.end_period
    )
    return c ? c.course_name : ''
  },

  onWeek(e) {
    const week = Number(e.detail.value) + 1
    this.setData({ currentWeek: week })
    this.loadSchedule(week)
  }
})
