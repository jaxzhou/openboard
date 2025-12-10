import { defineStore } from 'pinia'
import { login as loginAPI, logout as logoutAPI, getUserProfile, updateUserProfile } from '@/api/auth'

export const useUserStore = defineStore('user', {
  state: () => ({
    user: null,
    isLoading: false,
    error: null
  }),
  
  getters: {
    isAuthenticated: (state) => !!state.user
  },
  
  actions: {
    // 登录
    async login(credentials) {
      this.isLoading = true
      this.error = null
      
      try {
        const response = await loginAPI(credentials)
        const { token, user } = response.data || response
        
        // 保存token到localStorage
        localStorage.setItem('token', token)
        
        // 更新用户信息
        this.user = user
        
        return true
      } catch (error) {
        this.error = error.response?.data?.message || error.message || '登录失败'
        return false
      } finally {
        this.isLoading = false
      }
    },
    
    // 登出
    async logout() {
      try {
        await logoutAPI()
      } finally {
        // 无论API调用成功与否，都清除本地状态
        this.user = null
        localStorage.removeItem('token')
      }
    },
    
    // 获取当前用户信息
    async fetchUserInfo() {
      this.isLoading = true
      
      try {
        const response = await getUserProfile()
        this.user = response.data || response
        return this.user
      } catch (error) {
        // 如果获取用户信息失败，可能是token过期，清除用户状态
        this.logout()
        return null
      } finally {
        this.isLoading = false
      }
    },
    
    // 更新用户信息
    async updateProfile(data) {
      this.isLoading = true
      
      try {
        const response = await updateUserProfile(data)
        this.user = response.data || response
        return true
      } catch (error) {
        this.error = error.response?.data?.message || error.message || '更新失败'
        return false
      } finally {
        this.isLoading = false
      }
    }
  }
})