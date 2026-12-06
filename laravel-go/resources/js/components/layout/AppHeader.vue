<template>
  <el-row>
    <el-col :span="18">
      <el-breadcrumb separator="/" class="header-item">
        <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
        <el-breadcrumb-item v-if="route.meta.title && route.path !== '/' && route.path !== '/dashboard'">
          {{ route.meta.title }}
        </el-breadcrumb-item>
      </el-breadcrumb>
    </el-col>
    <el-col :span="6" style="text-align: right; padding-right: 25px">
      <el-dropdown v-if="user.token" trigger="hover" class="header-item" style="cursor: pointer">
        <span class="el-dropdown-link">{{ user.username }}</span>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item @click="changePwd">修改密码</el-dropdown-item>
            <el-dropdown-item @click="logout">退出登录</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </el-col>
  </el-row>
</template>

<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const router = useRouter()
const user = useUserStore()

function changePwd() {
  router.push('/user/password')
}

function logout() {
  user.logout()
  router.push('/user/login')
}
</script>

<style scoped>
.header-item {
  height: var(--el-header-height);
  line-height: var(--el-header-height);
}
</style>
