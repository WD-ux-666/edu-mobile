<template>
  <view class="page">
    <view v-if="loading" class="state">加载中…</view>
    <view v-else-if="list.length === 0" class="state">暂无公告</view>
    <view v-else class="list">
      <view
        class="item"
        v-for="item in list"
        :key="item.id"
        @tap="openDetail(item.id)"
      >
        <view class="top">
          <text class="tag">{{ item.category }}</text>
          <text class="title">{{ item.title }}</text>
        </view>
        <text class="date">{{ item.published_at }}</text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { onLoad } from '@dcloudio/uni-app';
import { get } from '@/utils/request';

interface AnnouncementItem {
  id: number;
  title: string;
  category: string;
  published_at: string;
}

const list = ref<AnnouncementItem[]>([]);
const loading = ref(true);

onLoad(async () => {
  try {
    const data = await get<{ list: AnnouncementItem[] }>('/api/announcement/list');
    list.value = data.list || [];
  } catch (_e) {
    // request.ts 已处理 401 / toast
  } finally {
    loading.value = false;
  }
});

function openDetail(id: number) {
  uni.navigateTo({ url: `/pages/notice/detail?id=${id}` });
}
</script>

<style>
.page {
  min-height: 100vh;
  background: #f5f6fa;
  box-sizing: border-box;
}

.state {
  text-align: center;
  padding: 60rpx;
  color: #999;
  font-size: 26rpx;
}

.list {
  padding: 20rpx;
}

.item {
  background: #fff;
  border-radius: 16rpx;
  padding: 24rpx;
  margin-bottom: 16rpx;
}

.top {
  display: flex;
  align-items: flex-start;
}

.tag {
  flex: none;
  margin-right: 12rpx;
  padding: 4rpx 12rpx;
  font-size: 22rpx;
  color: #3a4a6b;
  background: #eef1f7;
  border-radius: 8rpx;
}

.title {
  font-size: 30rpx;
  font-weight: 500;
  color: #333;
  line-height: 1.4;
}

.date {
  display: block;
  margin-top: 12rpx;
  font-size: 24rpx;
  color: #999;
}
</style>
