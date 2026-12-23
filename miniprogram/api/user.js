const {request} = require('../utils/request')

module.exports = {
    getProfile: ()=>request('/user/profile')
}