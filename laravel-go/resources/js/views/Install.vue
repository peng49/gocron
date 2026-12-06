<template>
  <div class="install-page">
    <el-card class="install-card">
      <h2>gocron 安装</h2>
      <el-result
        v-if="installed"
        icon="success"
        title="系统已安装"
        sub-title="请使用管理员账号登录"
      >
        <template #extra>
          <el-button type="primary" @click="$router.push('/user/login')">去登录</el-button>
        </template>
      </el-result>
      <el-result
        v-else
        icon="info"
        title="尚未安装"
        sub-title="当前版本复用旧版数据库，请先用旧版完成安装或导入现有数据"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { installApi } from '@/api'

const installed = ref(false)

onMounted(async () => {
  try {
    installed.value = await installApi.status()
  } catch {
    installed.value = false
  }
})
</script>

<style scoped>
.install-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7f9;
}

.install-card {
  width: 520px;
}
</style>
