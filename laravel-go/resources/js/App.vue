<template>
  <router-view v-if="isBlank" />
  <el-container v-else class="top-container">
    <el-aside width="200px">
      <AppAside />
    </el-aside>
    <el-container>
      <AppMain />
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppAside from '@/components/layout/AppAside.vue'
import AppMain from '@/components/layout/AppMain.vue'

const route = useRoute()
const isBlank = computed(() => !!route.meta.blank)
</script>
