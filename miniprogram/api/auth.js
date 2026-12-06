// api/auth.js
const { request } = require('../utils/request')

module.exports = {
  // 学号 + 密码登录
  login: (username, password) =>
    request('/auth/login', {
      method: 'POST',
      data: { username, password }
    })
}
