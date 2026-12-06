<template>
  <el-scrollbar style="width: 100%">
    <el-header class="header-container">
      <AppHeader />
    </el-header>
    <el-main>
      <router-view />
    </el-main>
  </el-scrollbar>
</template>

<script setup lang="ts">
import AppHeader from './AppHeader.vue'
</script>

<style scoped>
.header-container {
  border-bottom: 1px solid #eee;
  background-color: #fff;
}
</style>
