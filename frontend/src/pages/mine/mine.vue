<template>
  <view class="page">
    <view class="card" v-if="user">
      <view class="card-title">个人信息</view>
      
      <view class="row"><text class="label">姓名</text><text class="value">{{ user.name }}</text></view>
      <view class="row"><text class="label">学号</text><text class="value">{{ user.username }}</text></view>
      <view class="row"><text class="label">学院</text><text class="value">{{ user.college || '—' }}</text></view>
      <view class="row"><text class="label">专业</text><text class="value">{{ user.major || '—' }}</text></view>
      <view class="row"><text class="label">年级</text><text class="value">{{ user.grade || '—' }}</text></view>
      <view class="row"><text class="label">班级</text><text class="value">{{ user.class_name || '—' }}</text></view>
    </view>

    <view class="empty" v-else>
      <text>当前未登录</text>
      <text class="link" @tap="goLogin">去登录</text>
    </view>
    
    <view class="btn-logout" v-if="user" @tap="onLogout">退出登录</view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { get } from '@/utils/request';

interface UserProfile {
  id:number;
  username:string;
  name:string;
  role:string;
  college?:string;
  major?:string;
  grade?:string;
  class_name?:string;
}

const user =ref<UserProfile | null>(null);

onShow(async () =>{
  user.value = uni.getStorageSync('user') || null;
  if(!uni.getStorageSync('token')) return;

  try{
    const profile = await get<UserProfile>('/api/user/profile');
    user.value = profile;
    uni.setStorageSync('user',profile);
  }catch(_e){

  }
});

function goLogin() {
  uni.reLaunch({ url: '/pages/login/login' });
}

function onLogout(){
  uni.showModal({
    title:'提示',
    content:'确定退出吗',
    success:(res) =>{
      if (res.confirm){
        uni.removeStorageSync('token');
        uni.removeStorageSync('user');
        uni.reLaunch({url:'/pages/login/login'});
      }
    }
  })
 }



</script>

<style>
.page{
  min-height: 100vh;
  background: #f5f6fa;
  padding: 20rpx;
  box-sizing: border-box;
}
.card{
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
}
.card-title{
  margin-bottom: 16rpx;
  font-size: 30rpx;
  font-weight: 600;
  color: #3a4a6b;
}
.row{
  display: flex;
  padding: 16rpx 0;
  border-bottom: 1px solid #f0f0f0;
}

.row:last-child{
  border-bottom: none;
}
.label{
  width: 120rpx;
  color: #999;
}
.value{
  flex: 1;
  color: #333;
}
.empty{
  padding: 80rpx 0;
  text-align: center;
  color: #999;
  font-size: 26rpx;
}
.link{
  margin-left: 8rpx;
  color: #3a4a6b;
}
.btn-logout{
  margin: 40rpx;
  padding: 22rpx 0;
  text-align: center;
  font-size: 28rpx;
  color: #d93025;
  background: #fff;
  border: 1rpx solid #d93025;
  border-radius: 48rpx;
}

</style>
