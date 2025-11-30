<template>
  <nav class="navbar navbar-expand-lg navbar-light bg-light">
    <div class="container">
      <router-link class="navbar-brand" to="/">MégaCoinche</router-link>
      
      <div class="navbar-nav ms-auto">
        <template v-if="authStore.isLoggedIn">
          <router-link class="nav-link" to="/">Home</router-link>
          <router-link class="nav-link" to="/lobby">Lobby</router-link>
          <router-link class="nav-link" to="/profile">Profile</router-link>
          <a class="nav-link" href="#" @click.prevent="handleLogout">Logout</a>
        </template>
        <template v-else>
          <router-link class="nav-link" to="/">Home</router-link>
          <router-link class="nav-link" to="/login">Login</router-link>
          <router-link class="nav-link" to="/register">Register</router-link>
        </template>
      </div>
    </div>
  </nav>
</template>

<script>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'Navigation',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    return {
      router,
      authStore
    }
  },
  methods: {
    handleLogout() {
      this.authStore.logout()
      this.router.push('/')
    }
  }
}
</script>
