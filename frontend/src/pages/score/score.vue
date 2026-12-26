<template>
  <view class="page">
    <view v-if="loading" class="state">加载中…</view>

    <view v-else-if="list.length === 0" class="state">暂无成绩数据</view>

    <view v-else class="list">
      <view class="item" v-for="item in list" :key="item.id">
        <view class="left">
          <text class="name">{{ item.name }}</text>
          <text class="sub">{{ item.term }} ·{{ item.teacher }} · {{ item.credit }}学分</text>
        </view>
        <text class="score" :class="scoreClass(item.score)">
          {{ item.score === null ? '未出分': item.score }}
        </text>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import {ref} from 'vue'
import { onShow } from '@dcloudio/uni-app';
import { get } from '@/utils/request';


interface ScoreItem {
  id: number;
  course_code: string;
  name: string;
  teacher: string;
  credit: number;
  term: string;
  score: number | null;
}

const list = ref<ScoreItem[]>([]);
const loading = ref(true);

onShow(async () =>{
  loading.value = true;
  try{
    const data = await get<{list: ScoreItem[]}>('/api/score/list');
    list.value =data.list || [];
  }catch(_e){

  }finally{
    loading.value =false;
  }
})

function scoreClass(score: number| null){
  if(score === null) return 'pending';
  return score >= 60 ? 'ok' : 'fail';
}

</script>

<style>
.page{
  min-height: 100vh;
  background: #f5f6fa;
  padding: 20rpx;
  box-sizing: border-box;
}
.state{
  text-align: center;
  padding: 60rpx;
  color: #999;
  font-size: 26rpx;
}
.item{
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  margin-bottom: 16rpx;
  padding: 24rpx;
  border-radius: 16rpx;
}
.left{
  display: flex;
  flex-direction: column;
}
.name{
  font-size: 30rpx;
  font-weight: 500;
  color: #333;
}
.sub{
  margin-top: 8rpx;
  font-size: 24rpx;
  color: #999;
}
.score{
  font-size: 36rpx;
  font-weight: 700;
}
.score.ok{
  color: #35a15a;
}
.score.fail{
  color: #d93025;
}
.score.pending{
  font-size: 24rpx;
  color: #999;
  font-weight: 400;
}

</style>