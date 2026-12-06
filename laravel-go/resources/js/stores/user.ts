import { defineStore } from 'pinia'
import { userApi } from '@/api'

export const useUserStore = defineStore('user', {
  state: () => ({
    token: localStorage.getItem('token') || '',
    uid: Number(localStorage.getItem('uid') || 0),
    username: localStorage.getItem('username') || '',
    isAdmin: localStorage.getItem('is_admin') === '1',
  }),
  getters: {
    loggedIn: (state) => !!state.token,
  },
  actions: {
    async login(username: string, password: string) {
      const result = await userApi.login(username, password)
      this.token = result.token
      this.uid = result.uid
      this.username = result.username
      this.isAdmin = Number(result.is_admin) === 1
      localStorage.setItem('token', result.token)
      localStorage.setItem('uid', String(result.uid))
      localStorage.setItem('username', result.username)
      localStorage.setItem('is_admin', String(result.is_admin))
    },
    logout() {
      this.token = ''
      this.uid = 0
      this.username = ''
      this.isAdmin = false
      localStorage.clear()
    },
  },
})
