import { defineStore } from 'pinia'
import { systemApi } from '@/api'

export const useAppStore = defineStore('app', {
  state: () => ({
    title: 'gocron',
    logo: '',
    currentPath: '/dashboard',
    breadcrumb: [] as string[],
  }),
  actions: {
    async loadSettings() {
      if (!localStorage.getItem('token')) return
      try {
        const settings = await systemApi.setting()
        this.title = settings.title || 'gocron'
        this.logo = settings.logo || ''
      } catch {
        // login page may not have a token yet
      }
    },
    setPath(path: string) {
      this.currentPath = path
    },
  },
})
