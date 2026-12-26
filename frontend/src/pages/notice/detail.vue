<template>
  <view class="page">
    <view v-if="loading" class="state">加载中…</view>
    <view v-else-if="detail" class="article">
      <view class="title">{{ detail.title }}</view>
      <view class="meta">{{ detail.category }} · {{ detail.published_at }}</view>
      <view class="content">{{ detail.content }}</view>
    </view>
    <view v-else class="state">公告不存在</view>
  </view>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { onLoad } from '@dcloudio/uni-app';
import { get } from '@/utils/request';

interface AnnouncementDetail {
  id: number;
  title: string;
  category: string;
  content: string;
  published_at: string;
}

const detail = ref<AnnouncementDetail | null>(null);
const loading = ref(true);

onLoad(async (options: any) => {
  const id = options?.id;
  if (!id) {
    loading.value = false;
    return;
  }
  try {
    const data = await get<AnnouncementDetail>('/api/announcement/detail', { id });
    detail.value = data;
  } catch (_e) {
    // request.ts 已处理 401 / toast
  } finally {
    loading.value = false;
  }
});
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

.article {
  padding: 30rpx;
  background: #fff;
  min-height: 100vh;
  box-sizing: border-box;
}

.title {
  font-size: 36rpx;
  font-weight: 600;
  color: #333;
  line-height: 1.4;
}

.meta {
  margin-top: 16rpx;
  padding-bottom: 20rpx;
  border-bottom: 1rpx solid #eee;
  font-size: 24rpx;
  color: #999;
}

.content {
  margin-top: 24rpx;
  font-size: 28rpx;
  color: #333;
  line-height: 1.8;
  white-space: pre-wrap;
}
</style>
