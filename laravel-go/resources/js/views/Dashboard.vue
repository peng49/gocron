<template>
  <div v-loading="loading">
    <el-row :gutter="12">
      <el-col :span="6" v-for="card in cards" :key="card.key">
        <el-card shadow="hover">
          <div class="stat-card">
            <div class="icon">
              <el-icon><component :is="card.icon" /></el-icon>
            </div>
            <div class="data">
              <div>{{ card.label }}</div>
              <span>{{ data.totalGroup[card.key] || 0 }}</span>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row style="margin-top: 15px" :gutter="12">
      <el-col :span="10">
        <el-card shadow="hover">
          <div ref="projectTasksEl" style="height: 300px"></div>
        </el-card>
      </el-col>
      <el-col :span="14">
        <el-card shadow="hover">
          <div ref="usersEl" style="height: 300px"></div>
        </el-card>
      </el-col>
    </el-row>

    <el-row style="margin-top: 15px" :gutter="12">
      <el-col :span="24">
        <el-card shadow="hover">
          <div ref="projectNewEl" style="height: 400px"></div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import * as echarts from 'echarts'
import { dashboardApi } from '@/api'
import type { DashboardData } from '@/api/types'

const cards = [
  { key: 'taskCount', label: '任务总数', icon: 'AlarmClock' },
  { key: 'processCount', label: '进程总数', icon: 'House' },
  { key: 'userCount', label: '用户总数', icon: 'User' },
  { key: 'projectCount', label: '项目总数', icon: 'FolderAdd' },
]

const data = reactive<DashboardData>({
  totalGroup: {},
  activeUsers: [],
  projectTasks: [],
  projectNewX: [],
  projectNewCharts: [],
})

const loading = ref(true)
const projectTasksEl = ref<HTMLDivElement>()
const usersEl = ref<HTMLDivElement>()
const projectNewEl = ref<HTMLDivElement>()
const charts: echarts.ECharts[] = []

function disposeCharts() {
  charts.forEach((chart) => chart.dispose())
  charts.length = 0
}

function renderCharts() {
  disposeCharts()
  if (!projectTasksEl.value || !usersEl.value || !projectNewEl.value) return

  const projectTaskChart = echarts.init(projectTasksEl.value)
  projectTaskChart.setOption({
    title: { text: '项目任务数', left: 'center' },
    tooltip: { trigger: 'item' },
    legend: { orient: 'vertical', left: 'left' },
    series: [
      {
        type: 'pie',
        radius: '50%',
        data: data.projectTasks,
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)',
          },
        },
      },
    ],
  })
  charts.push(projectTaskChart)

  const userChart = echarts.init(usersEl.value)
  userChart.setOption({
    title: { text: '30天活跃用户' },
    tooltip: { trigger: 'item' },
    xAxis: {
      type: 'category',
      data: data.activeUsers.map((user) => user.username),
    },
    yAxis: { type: 'value' },
    series: [
      {
        type: 'bar',
        data: data.activeUsers.map((user) => user.count),
      },
    ],
  })
  charts.push(userChart)

  const projectNewChart = echarts.init(projectNewEl.value)
  projectNewChart.setOption({
    title: { text: '14周内系统新增数据' },
    tooltip: { trigger: 'axis' },
    legend: {},
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true,
    },
    toolbox: {
      feature: { saveAsImage: {} },
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: data.projectNewX,
    },
    yAxis: { type: 'value' },
    series: data.projectNewCharts,
  })
  charts.push(projectNewChart)
}

function resize() {
  charts.forEach((chart) => chart.resize())
}

onMounted(async () => {
  try {
    const result = await dashboardApi.index()
    Object.assign(data, result)
    await nextTick()
    renderCharts()
  } finally {
    loading.value = false
  }
  window.addEventListener('resize', resize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  disposeCharts()
})
</script>

<style scoped>
.stat-card {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.icon .el-icon {
  font-size: 40px;
}

.data {
  text-align: right;
  white-space: nowrap;
  margin-left: 12px;
}

.data > span {
  display: block;
  font-size: 24px;
  line-height: 1.2;
  font-weight: 700;
  color: #001529;
}
</style>
