<template>
  <div class="login-page">
    <el-card class="login-card">
      <div class="brand">
        <img v-if="app.logo" :src="app.logo" alt="logo" />
        <h2>{{ app.title }}</h2>
        <p class="muted">定时任务管理系统</p>
      </div>
      <el-form :model="form" label-position="top" @submit.prevent="submit">
        <el-form-item label="用户名">
          <el-input v-model="form.username" size="large" placeholder="用户名或邮箱" autofocus />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" size="large" show-password @keyup.enter="submit" />
        </el-form-item>
        <el-button type="primary" size="large" style="width: 100%" :loading="loading" @click="submit">
          登录
        </el-button>
      </el-form>
      <p class="hint muted">默认管理员：admin / admin123</p>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'

const router = useRouter()
const route = useRoute()
const user = useUserStore()
const app = useAppStore()
const loading = ref(false)
const form = reactive({ username: '', password: '' })

onMounted(() => app.loadSettings())

async function submit() {
  if (!form.username || !form.password) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    await user.login(form.username, form.password)
    await app.loadSettings()
    const redirect = (route.query.redirect as string) || '/dashboard'
    router.replace(redirect)
  } catch (error: any) {
    ElMessage.error(error?.message || '登录失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #001529 0%, #0f2438 55%, #1f4f7a 100%);
}

.login-card {
  width: 380px;
  border-radius: 10px;
  box-shadow: 0 18px 60px rgba(0, 0, 0, 0.35);
}

.brand {
  text-align: center;
  margin-bottom: 20px;
}

.brand img {
  width: 56px;
  height: 56px;
  border-radius: 28px;
}

.brand h2 {
  margin: 8px 0 0;
}

.hint {
  text-align: center;
  margin-bottom: 0;
  font-size: 12px;
}
</style>
