<template>
  <view class="page">
    <view class="hero">
      <view class="hello">你好，{{ user?.name || '同学' }}</view>
      <view class="sub" v-if="user">
        {{ user.college || '教务通' }}{{ user.major ? ' · ' + user.major : '' }}
      </view>
      <view class="sub" v-else>欢迎使用教务通</view>
    </view>

    <view class="entry-card" @tap="goNotice">
      <view class="entry-main">
        <view class="entry-title">通知公告</view>
        <view class="entry-desc">查看教务通知与校园活动</view>
      </view>
      <view class="entry-arrow">›</view>
    </view>

    <view class="login-tip" v-if="!loggedIn">
      <text>当前未登录，</text>
      <text class="link" @tap="goLogin">去登录</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { onShow } from '@dcloudio/uni-app';
import { get } from '@/utils/request';

interface UserProfile {
  id: number;
  username: string;
  name: string;
  role: string;
  college?: string;
  major?: string;
  grade?: string;
  class_name?: string;
}

const user = ref<UserProfile | null>(null);
const loggedIn = ref(false);

onShow(async () => {
  loggedIn.value = !!uni.getStorageSync('token');
  user.value = uni.getStorageSync('user') || null;
  if (!loggedIn.value) return;

  try {
    const profile = await get<UserProfile>('/api/user/profile');
    user.value = profile;
    uni.setStorageSync('user', profile);
  } catch (_e) {
    // request.ts 已处理 401 / toast
  }
});

function goNotice() {
  if (!loggedIn.value) {
    uni.reLaunch({ url: '/pages/login/login' });
    return;
  }
  uni.navigateTo({ url: '/pages/notice/notice' });
}

function goLogin() {
  uni.reLaunch({ url: '/pages/login/login' });
}
</script>

<style>
.page {
  min-height: 100vh;
  background: #f5f6fa;
  padding: 24rpx;
  box-sizing: border-box;
}

.hero {
  background: #3a4a6b;
  color: #fff;
  border-radius: 20rpx;
  padding: 36rpx 30rpx;
}

.hello {
  font-size: 40rpx;
  font-weight: 600;
}

.sub {
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #d6dcec;
}

.entry-card {
  margin-top: 24rpx;
  background: #fff;
  border-radius: 16rpx;
  padding: 30rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.entry-title {
  font-size: 32rpx;
  font-weight: 500;
  color: #333;
}

.entry-desc {
  margin-top: 8rpx;
  font-size: 24rpx;
  color: #999;
}

.entry-arrow {
  font-size: 40rpx;
  color: #999;
}

.login-tip {
  margin-top: 24rpx;
  text-align: center;
  font-size: 24rpx;
  color: #999;
}

.link {
  color: #3a4a6b;
}
</style>
