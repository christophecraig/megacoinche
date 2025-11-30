// middleware/auth-guard.js
import { useAuthStore } from '../stores/auth'

export const requireAuth = async (to, from, next) => {
  const authStore = useAuthStore()
  
  // If user is not authenticated, redirect to login
  if (!authStore.isLoggedIn) {
    // Try to load user from token if exists
    const token = localStorage.getItem('token')
    if (token) {
      try {
        // In a real implementation, we'd verify the token with the server
        // For now we'll just make sure the token exists
        if (token) {
          // We could call an endpoint like API.auth.getProfile() to verify
          await authStore.loadProfile()
        }
      } catch (error) {
        // If token verification fails, remove it and redirect to login
        localStorage.removeItem('token')
        next('/login')
        return
      }
    } else {
      // No token, redirect to login
      next('/login')
      return
    }
  }
  
  // User is authenticated, proceed
  next()
}

export const guestOnly = (to, from, next) => {
  const authStore = useAuthStore()
  
  // If user is already authenticated, redirect to lobby
  if (authStore.isLoggedIn) {
    next('/lobby')
    return
  }
  
  // User is not authenticated, allow access to auth pages
  next()
}
