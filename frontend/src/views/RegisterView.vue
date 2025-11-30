<template>
  <div class="container mt-4">
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card">
          <h2 class="mb-4">Create New Account</h2>
          
          <form @submit.prevent="handleRegister" class="row g-3">
            <div class="col-md-12">
              <label for="email" class="form-label">Email</label>
              <input 
                id="email"
                v-model="email" 
                type="email" 
                class="form-control" 
                required
              >
            </div>
            
            <div class="col-md-12">
              <label for="username" class="form-label">Username</label>
              <input 
                id="username"
                v-model="username" 
                type="text" 
                class="form-control" 
                required
              >
            </div>
            
            <div class="col-md-12">
              <label for="password" class="form-label">Password</label>
              <input 
                id="password"
                v-model="password" 
                type="password" 
                class="form-control" 
                required
              >
            </div>
            
            <div v-if="errorMessage" class="alert alert-danger col-md-12">
              {{ errorMessage }}
            </div>
            
            <div class="col-md-12">
              <button type="submit" class="btn btn-primary w-100" :disabled="loading">
                <span v-if="loading">Creating Account...</span>
                <span v-else>Register</span>
              </button>
            </div>
          </form>
          
          <div class="mt-3 text-center">
            <p>Already have an account? <router-link to="/login">Login</router-link></p>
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
  name: 'RegisterView',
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
      username: '',
      password: '',
      loading: false,
      errorMessage: ''
    }
  },
  methods: {
    async handleRegister() {
      this.loading = true
      this.errorMessage = ''
      
      try {
        await this.authStore.register({
          email: this.email,
          username: this.username,
          password: this.password
        })
        this.router.push('/lobby')
      } catch (error) {
        this.errorMessage = error.message || 'Registration failed'
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
