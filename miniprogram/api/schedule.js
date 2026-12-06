// api/schedule.js
const { request } = require('../utils/request')

module.exports = {
  // 获取某一周课表
  getSchedule: (week) =>
    request('/schedule', { data: { week } })
}
