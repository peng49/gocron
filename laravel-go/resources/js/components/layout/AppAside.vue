<template>
  <el-menu :default-active="route.path" router class="aside-menu">
    <li class="logo-container">
      <a href="#/" class="logo">
        <img v-if="app.logo" alt="logo" :src="app.logo" />
        <div class="title">{{ app.title }}</div>
      </a>
    </li>
    <el-menu-item index="/dashboard">
      <el-icon><Odometer /></el-icon>
      <span>首页</span>
    </el-menu-item>
    <el-sub-menu index="/project">
      <template #title>
        <el-icon><Folder /></el-icon>
        <span>项目管理</span>
      </template>
      <el-menu-item index="/project/index"><span>项目管理</span></el-menu-item>
      <el-menu-item index="/host/index"><span>节点管理</span></el-menu-item>
    </el-sub-menu>
    <el-sub-menu index="/task">
      <template #title>
        <el-icon><Timer /></el-icon>
        <span>任务管理</span>
      </template>
      <el-menu-item index="/task/index"><span>定时任务</span></el-menu-item>
      <el-menu-item index="/task/logs"><span>任务日志</span></el-menu-item>
    </el-sub-menu>
    <el-menu-item index="/process/index">
      <el-icon><VideoPlay /></el-icon>
      <span>进程管理</span>
    </el-menu-item>
    <el-menu-item v-if="user.isAdmin" index="/user/index">
      <el-icon><UserFilled /></el-icon>
      <span>用户管理</span>
    </el-menu-item>
    <el-sub-menu v-if="user.isAdmin" index="/system">
      <template #title>
        <el-icon><Setting /></el-icon>
        <span>系统管理</span>
      </template>
      <el-menu-item index="/system/setting"><span>系统设置</span></el-menu-item>
      <el-menu-item index="/system/login-log"><span>登录日志</span></el-menu-item>
      <el-menu-item index="/system/ldap"><span>登录认证</span></el-menu-item>
    </el-sub-menu>
  </el-menu>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const app = useAppStore()
const user = useUserStore()

onMounted(() => app.loadSettings())
</script>

<style scoped>
.logo-container {
  line-height: 1rem;
  border-bottom: 2px solid #000;
  height: 60px;
  margin-left: -10px;
  list-style: none;
}

.logo-container .logo {
  position: relative;
  display: flex;
  text-decoration: none;
  color: #fff;
}

.logo-container .logo img {
  height: 40px;
  width: 40px;
  border-radius: 20px;
}

.logo-container div.title {
  margin-left: 10px;
  line-height: 60px;
  font-size: 16px;
  font-weight: 700;
}

.aside-menu {
  --el-menu-bg-color: #001529;
  --el-menu-text-color: #bfcbd9;
  --el-menu-hover-bg-color: #001529;
  --el-menu-active-color: #fff;
  background-color: #001529;
  height: 100%;
  border-right: none;
}

.aside-menu :deep(.el-menu--inline) {
  background-color: #0f2438;
}

.aside-menu :deep(.el-menu--inline .el-menu-item) {
  background-color: #0f2438;
}

.aside-menu :deep(.el-menu--inline .el-menu-item:hover) {
  background-color: #0f2438;
  color: #fff;
}

.aside-menu :deep(.el-menu-item),
.aside-menu :deep(.el-sub-menu__title) {
  display: flex;
  align-items: center;
  color: #bfcbd9;
  list-style: none;
  cursor: pointer;
  position: relative;
  box-sizing: border-box;
  white-space: nowrap;
}

.aside-menu :deep(.el-menu-item:hover),
.aside-menu :deep(.el-sub-menu__title:hover) {
  color: #fff;
  background-color: #001529;
}

.aside-menu :deep(.el-menu--inline .el-menu-item:hover) {
  background-color: #0f2438;
}

.aside-menu :deep(.el-menu-item.is-active) {
  background-color: #409eff !important;
  color: #fff;
}
</style>
