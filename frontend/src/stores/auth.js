import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('token'),
    isAuthenticated: !!localStorage.getItem('token')
  }),

  actions: {
    async login(email, password) {
      try {
        // In a real implementation, this would call the API
        // const response = await API.auth.login({ email, password })
        // For now, we'll simulate a successful login
        const response = {
          token: 'fake-jwt-token-for-development',
          user: {
            id: 1,
            email: email,
            username: email.split('@')[0],
            message: 'Login successful'
          }
        }

        // Update state
        this.token = response.token
        this.user = response.user
        this.isAuthenticated = true

        // Store token in localStorage
        localStorage.setItem('token', response.token)
        
        return response
      } catch (error) {
        throw error
      }
    },

    async register(userData) {
      try {
        // In a real implementation, this would call the API
        // const response = await API.auth.register(userData)
        // For now, we'll simulate a successful registration
        const response = {
          token: 'fake-jwt-token-for-development',
          user: {
            id: 1,
            email: userData.email,
            username: userData.username,
            message: 'Registration successful'
          }
        }

        // Update state
        this.token = response.token
        this.user = response.user
        this.isAuthenticated = true

        // Store token in localStorage
        localStorage.setItem('token', response.token)
        
        return response
      } catch (error) {
        throw error
      }
    },

    logout() {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      localStorage.removeItem('token')
    }
  },

  getters: {
    currentUser: (state) => state.user,
    isLoggedIn: (state) => state.isAuthenticated
  }
})
