import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'

import App from './App.vue'

// Import views
import HomeView from './views/HomeView.vue'
import LoginView from './views/LoginView.vue'
import RegisterView from './views/RegisterView.vue'
import GameLobbyView from './views/GameLobbyView.vue'
import GameView from './views/GameView.vue'
import ProfileView from './views/ProfileView.vue'

const routes = [
  { path: '/', component: HomeView },
  { path: '/login', component: LoginView },
  { path: '/register', component: RegisterView },
  { 
    path: '/lobby', 
    component: GameLobbyView,
    beforeEnter: (to, from, next) => {
      // Check if user is authenticated
      const token = localStorage.getItem('token')
      if (!token) {
        next('/login')
      } else {
        next()
      }
    }
  },
  { 
    path: '/game/:id', 
    component: GameView,
    props: true,
    beforeEnter: (to, from, next) => {
      // Check if user is authenticated
      const token = localStorage.getItem('token')
      if (!token) {
        next('/login')
      } else {
        next()
      }
    }
  },
  { 
    path: '/profile', 
    component: ProfileView,
    beforeEnter: (to, from, next) => {
      // Check if user is authenticated
      const token = localStorage.getItem('token')
      if (!token) {
        next('/login')
      } else {
        next()
      }
    }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)
app.mount('#app')

