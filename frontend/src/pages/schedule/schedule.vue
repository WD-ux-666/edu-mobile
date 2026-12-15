<template>
  <view class="page">
    <!-- 周次切换 -->
     <view class="week-bar">
      <view class="arrow" @tap="changeWeek(-1)">‹</view>
      <picker :range = "weekLabels" :value = "currentWeek -1" @change = "onPickWeek">
        <view class="week-text">第{{ currentWeek }}周 ▾</view>
      </picker>
      <view class="arrow" @tap = "changeWeek(1)">›</view>
     </view>


  <view class="grid">
    <view class="row head">
      <view class="cell idx"></view>
      <view class="cell" v-for="name in dayName" :key="name">{{ name }}</view>
    </view>

    <view class = "row" v-for="(cells,ri) in row" :key="ri">
      <view class="cell idx"> {{ ri + 1 }}</view>
      <view class="cell" v-for="(cell,ci) in cells" :key="ci">
        <view v-if = "cell.has" class="course" :class="{cont:!cell.isStart}">
          <template v-if="cell.isStart">
            <text class="name">{{ cell.name }}</text>
            <text class="room">{{ cell.room }}</text>
          </template>
        </view>
      </view>
    </view>
  </view>

  <view class="hint">共 {{ list.length }} 门课 · 左右切换周次</view>
</view>
</template>

<script setup lang="ts">
// 课表页骨架

import { computed,onMounted,ref } from 'vue';
import {get} from '@/utils/request'

interface scheduleItem {
  id: number
  day_of_week: number
  start_period: number
  end_period: number
  classroom: string
  course_name: string
  teacher: string
  course_code: string
  credit: number
}

interface scheduleData {
  week: number
  list: scheduleItem[]
}
// 每个格子的渲染数据（摊平成基本类型，模板里不用做 null 判断）
interface Cell {
  has: boolean
  isStart: boolean
  name: string
  room: string
}
const dayName =['一', '二', '三', '四', '五', '六', '日']
const weekLabels = Array.from({length: 20}, (_, i) =>`第 ${i + 1} 周`)

const currentWeek = ref(15)
const list = ref<scheduleItem[]>([])

const row = computed<Cell[][]>(() =>{
  const result :Cell[][] = []
  for (let period = 1; period <= 8; period++){
    const row: Cell[] = []
    for (let day = 1; day <= 7; day++){
      const item = list.value.find(
        (c) => c.day_of_week ===day && period >= c.start_period && period <= c.end_period
      )
      row.push({
        has: !!item,
        isStart: !!item && item.start_period === period,
        name: item ? item.course_name : '',
        room: item ? item.classroom : ''
      })
    }
    result.push(row)
  }
  return result
})

async function loadWeek(week:number){
  try{
    const data = await get<scheduleData>('/api/schedule',{week})
    list.value = data.list
    currentWeek.value = data.week
  } catch (e) {

  }
}

function changeWeek(delta:number){
  const next =currentWeek.value +delta
  if (next < 1 || next >20) return
  loadWeek(next)
}

function onPickWeek(e:any) {
  loadWeek(Number(e.detail.value) + 1)
}
onMounted(() => loadWeek(currentWeek.value))

</script>


<style>
.page{
  min-height: 100vh;
  background: #f5f6fa;
  padding: 20rpx 20rpx;
  box-sizing: border-box;
}
.week-bar{
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 24rpx;
  padding: 16rpx 0 24rpx;
}
.arrow{
  width: 60rpx;
  height: 60rpx;
  line-height: 56rpx;
  text-align: center;
  background: #fff;
  border-radius: 50%;
  color: #3a4a6b;
  font-size: 36rpx;
}
.week-text{
  font-size: 30rpx;
  color: #3a4a6b;
  font-weight: bold;
}
.grid{
  background: #fff;
  border-radius: 12rpx;
  overflow: hidden;
}
.row{
  display: flex;
  border-bottom: 1rpx solid #eee;
}
.row:last-child{
  border-bottom: none;
}
.cell{
  flex: 1;
  min-height: 104rpx;
  border-right:1rpx solid #eee ;
  padding: 4rpx;
  box-sizing: border-box;
}
.cell:last-child{
  border-right: none;
}
.cell.idx{
  flex: 0 0 42rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #9aa3b5;

}
.head .cell {
  min-height: 64rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24rpx;
  color: #3a4a6b;
  background: #eef1f7;
}
.course {
  height: 100%;
  background: #e8f0fe;
  border-radius: 6rpx;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 2rpx 4rpx;
  box-sizing: border-box;
}
.course.cont {
  background: #f2f6ff;
}
.name {
  font-size: 20rpx;
  color: #1967d2;
  line-height: 1.3;
  word-break: break-all;
}
.room {
  font-size: 18rpx;
  color: #7b8aa5;
  margin-top: 4rpx;
}
.hint {
  margin-top: 20rpx;
  text-align: center;
  font-size: 22rpx;
  color: #9aa3b5;
}


</style>