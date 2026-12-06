import { createRouter, createWebHashHistory } from 'vue-router'
import { useUserStore } from '@/stores/user'
import { useAppStore } from '@/stores/app'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('@/views/Dashboard.vue'),
      meta: { title: '首页' },
    },
    {
      path: '/task/index',
      name: 'task-index',
      component: () => import('@/views/task/List.vue'),
      meta: { title: '定时任务' },
    },
    {
      path: '/task/create',
      name: 'task-create',
      component: () => import('@/views/task/Edit.vue'),
      meta: { title: '新建任务' },
    },
    {
      path: '/task/edit/:id',
      name: 'task-edit',
      component: () => import('@/views/task/Edit.vue'),
      meta: { title: '编辑任务' },
    },
    {
      path: '/task/logs',
      name: 'task-logs',
      component: () => import('@/views/task/Log.vue'),
      meta: { title: '任务日志' },
    },
    {
      path: '/host/index',
      name: 'host-index',
      component: () => import('@/views/host/List.vue'),
      meta: { title: '节点管理' },
    },
    {
      path: '/project/index',
      name: 'project-index',
      component: () => import('@/views/project/List.vue'),
      meta: { title: '项目管理' },
    },
    {
      path: '/process/index',
      name: 'process-index',
      component: () => import('@/views/Process.vue'),
      meta: { title: '进程管理' },
    },
    {
      path: '/user/index',
      name: 'user-index',
      component: () => import('@/views/user/List.vue'),
      meta: { title: '用户管理', admin: true },
    },
    {
      path: '/user/password',
      name: 'user-password',
      component: () => import('@/views/user/MyPassword.vue'),
      meta: { title: '修改密码' },
    },
    {
      path: '/system/setting',
      name: 'system-setting',
      component: () => import('@/views/system/Setting.vue'),
      meta: { title: '系统设置', admin: true },
    },
    {
      path: '/system/login-log',
      name: 'login-log',
      component: () => import('@/views/system/LoginLog.vue'),
      meta: { title: '登录日志', admin: true },
    },
    {
      path: '/system/ldap',
      name: 'system-ldap',
      component: () => import('@/views/system/Ldap.vue'),
      meta: { title: '登录认证', admin: true },
    },
    {
      path: '/user/login',
      name: 'login',
      component: () => import('@/views/Login.vue'),
      meta: { blank: true, title: '登录' },
    },
    {
      path: '/install',
      name: 'install',
      component: () => import('@/views/Install.vue'),
      meta: { blank: true, title: '安装' },
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('@/views/NotFound.vue'),
      meta: { blank: true, title: '404' },
    },
  ],
})

router.beforeEach((to) => {
  const user = useUserStore()
  if (to.meta.blank) return true
  if (!user.token) {
    return { path: '/user/login', query: { redirect: to.fullPath } }
  }
  if (to.meta.admin && !user.isAdmin) {
    return { path: '/dashboard' }
  }
  return true
})

router.afterEach((to) => {
  const app = useAppStore()
  app.setPath(to.path)
  document.title = `${to.meta.title || 'gocron'} - gocron`
})

export default router
