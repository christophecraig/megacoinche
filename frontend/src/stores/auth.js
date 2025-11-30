import { defineStore } from 'pinia'
import { API } from '../services/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('token'),
    isAuthenticated: !!localStorage.getItem('token')
  }),

  actions: {
    async login(email, password) {
      try {
        const response = await API.auth.login({ email, password })
        this.token = response.token
        this.user = response.user
        this.isAuthenticated = true

        // Set token in localStorage for persistence
        if (response.token) {
          localStorage.setItem('token', response.token)
        }
      } catch (error) {
        throw error
      }
    },

    async register(userData) {
      try {
        const response = await API.auth.register(userData)
        this.token = response.token
        this.user = response.user
        this.isAuthenticated = true

        // Set token in localStorage for persistence
        if (response.token) {
          localStorage.setItem('token', response.token)
        }
      } catch (error) {
        throw error
      }
    },

    async loadProfile() {
      if (!this.token) return

      try {
        const response = await API.auth.getProfile()
        this.user = response.user
        this.isAuthenticated = true
      } catch (error) {
        // If profile retrieval fails, the token might be invalid
        this.logout()
      }
    },

    logout() {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      localStorage.removeItem('token')
      API.auth.logout()
    }
  },

  getters: {
    currentUser(state) {
      return state.user
    },
    
    isLoggedIn(state) {
      return state.isAuthenticated
    }
  }
})
