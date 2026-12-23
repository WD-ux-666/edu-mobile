const {request} = require('../utils/request')

module.exports ={
    getList:() => request('/announcement/list'),
    getDetail:(id) => request('/announcement/detail',{data:{id}})
}