// api/score.js
const { request } = require('../utils/request')

module.exports = {
  // 成绩列表
  getScores: () => request('/score/list')
}
