<template>
  <div class="container mt-4">
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card">
          <div class="card-header">
            <h2 class="mb-0">Create New Account</h2>
          </div>
          <div class="card-body">
            <form @submit.prevent="handleRegister">
              <div class="mb-3">
                <label for="email" class="form-label">Email</label>
                <input 
                  id="email" 
                  v-model="form.email" 
                  type="email" 
                  class="form-control" 
                  required
                >
              </div>
              
              <div class="mb-3">
                <label for="username" class="form-label">Username</label>
                <input 
                  id="username" 
                  v-model="form.username" 
                  type="text" 
                  class="form-control" 
                  required
                  minlength="3"
                  maxlength="30"
                >
              </div>
              
              <div class="mb-3">
                <label for="password" class="form-label">Password</label>
                <input 
                  id="password" 
                  v-model="form.password" 
                  type="password" 
                  class="form-control" 
                  required
                  minlength="6"
                >
              </div>
              
              <div v-if="error" class="alert alert-danger" role="alert">
                {{ error }}
              </div>
              
              <button 
                type="submit" 
                class="btn btn-primary w-100" 
                :disabled="loading"
              >
                <span v-if="loading">Creating account...</span>
                <span v-else>Register</span>
              </button>
            </form>
            
            <div class="text-center mt-3">
              <p>Already have an account? <router-link to="/login">Login</router-link></p>
            </div>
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
      form: {
        email: '',
        username: '',
        password: ''
      },
      loading: false,
      error: ''
    }
  },
  methods: {
    async handleRegister() {
      this.loading = true
      this.error = ''
      
      try {
        await this.authStore.register({
          email: this.form.email,
          username: this.form.username,
          password: this.form.password
        })
        // Redirect to lobby after successful registration
        this.router.push('/lobby')
      } catch (err) {
        this.error = err.message || 'Registration failed'
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
