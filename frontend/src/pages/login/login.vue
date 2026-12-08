<template>
  <view class="login-box">
    <view class="logo">教务通</view>
    <view class="sub">邵阳职业技术学院 · 移动教务</view>

    <input class="input" v-model="username" placeholder="请输入学号" />
    <input class="input" v-model="password" password placeholder="请输入密码" />

    <button class="btn" :loading="loading" :disabled="loading" @tap="onLogin" >
    登录
    </button>

    <view class="tip">测试账号：20260001 / 123456</view>
   </view>
</template>

<script setup lang="ts">
import { ref } from 'vue';

interface LoginResp {
  code: number;
  message: string;
  data?: {
    token: string
    user: {id: number; username:string; name:string; role:string}
  }
}

const username = ref('20260001')
const password = ref('123456')
const loading = ref(false)

function post(path: string,data:any):Promise<LoginResp> {
  return new Promise((resolve,reject) =>{
    uni.request({
      url: path,
      method:'POST',
      data,
      success: (res) => resolve(res.data as LoginResp),
      fail: (err) => reject(err)
    })
  })
}
async function onLogin() {
  if (!username.value || !password.value){
    uni.showToast({title:'请输入账号密码',icon:'none'})
    return
  }

  loading.value = true
  try {
    const res = await post('/api/auth/login',{
      username:username.value,
      password:password.value,
    })
    
    if (res.code !== 0|| !res.data){
      uni.showToast({title:res.message || '登录失败',icon:'none'})
      return
    }

    uni.setStorageSync('token',res.data.token)
    uni.setStorageSync('user',res.data.user)
    uni.showToast({title:'登录成功',icon:'success'})

    setTimeout(() =>{
      uni.switchTab({url:'/pages/index/index'})
    },500)
  }catch (e){
    uni.showToast({title:'网络异常，检查后端是否启动',icon:'none'})
  }finally {
    loading.value = false
  }
}

</script>


<style>
.login-box {
  min-height: 100vh;
  padding: 160rpx 60rpx 0;
  display: flex;
  flex-direction: column;
  gap:32rpx;
  background: #f5f6fa;
  box-sizing: border-box;
}
.input {
  height:92rpx;
  background: #fff;
  border: 2rpx solid #e5e7ef;
  border-radius: 12rpx;
  padding: 0 24rpx;
  font-size: 30rpx;
}

.logo {
  font-size: 64rpx;
  font-weight: bold;
  color: #3a4a6b;
  text-align: center;
}

.sub {
  font-size: 24rpx;
  color: #9aa3b5;
  text-align: center;
  margin-bottom: 60rpx;
}
.btn {
  margin-top: 40rpx;
  height: 92rpx;
  line-height: 92rpx;
  background: #3a4a6b;
  color: #fff;
  font-size: 32rpx;
  border-radius: 12rpx;
}
.btn[disabled]{
  opacity: 0.6;
}
.tip{
  margin-top: 20rpx;
  font-size: 24rpx;
  color: #9aa3b5;
  text-align: center;
}


</style>