<template>
  <div class="container mt-4">
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card">
          <h2 class="mb-4">Login to Your Account</h2>
          
          <form @submit.prevent="handleLogin">
            <div class="form-group mb-3">
              <label for="email" class="form-label">Email</label>
              <input 
                id="email"
                v-model="email" 
                type="email" 
                class="form-input form-control" 
                required
              >
            </div>
            
            <div class="form-group mb-3">
              <label for="password" class="form-label">Password</label>
              <input 
                id="password"
                v-model="password" 
                type="password" 
                class="form-input form-control" 
                required
              >
            </div>
            
            <div v-if="errorMessage" class="alert alert-danger mb-3">
              {{ errorMessage }}
            </div>
            
            <button type="submit" class="btn btn-primary w-100" :disabled="loading">
              <span v-if="loading">Logging in...</span>
              <span v-else>Login</span>
            </button>
          </form>
          
          <div class="mt-3 text-center">
            <p>Don't have an account? <router-link to="/register">Register</router-link></p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'LoginView',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    return {
      router,
      authStore
    }
  },
  data() {
    return {
      email: '',
      password: '',
      loading: false,
      errorMessage: ''
    }
  },
  methods: {
    async handleLogin() {
      this.loading = true
      this.errorMessage = ''
      
      try {
        await this.authStore.login(this.email, this.password)
        this.router.push('/lobby')
      } catch (error) {
        this.errorMessage = error.message || 'Login failed'
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
