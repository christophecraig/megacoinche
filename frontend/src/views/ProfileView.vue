<template>
  <div class="container mt-4">
    <div class="row justify-content-center">
      <div class="col-md-8">
        <div class="card">
          <h2 class="mb-4">User Profile</h2>
          
          <div v-if="authStore.user" class="user-info">
            <h4>{{ authStore.user.username }}</h4>
            <p>Email: {{ authStore.user.email }}</p>
            <p>Member since: {{ formatDate(authStore.user.created_at) }}</p>
          </div>
          
          <!-- User Statistics -->
          <div class="mt-4">
            <h4>Statistics</h4>
            <ul class="list-group">
              <li class="list-group-item">
                <strong>Total Games:</strong> {{ userStats.total_games }}
              </li>
              <li class="list-group-item">
                <strong>Wins:</strong> {{ userStats.total_wins }}
              </li>
              <li class="list-group-item">
                <strong>Losses:</strong> {{ userStats.total_losses }}
              </li>
              <li class="list-group-item">
                <strong>Win Rate:</strong> {{ userStats.win_rate }}%
              </li>
            </ul>
          </div>
          
          <!-- Game History -->
          <div class="mt-4">
            <h4>Recent Games</h4>
            <div v-if="recentGames.length > 0" class="game-history">
              <div v-for="game in recentGames" :key="game.id" class="game-item card p-3 mb-2">
                <p>Game vs {{ game.opponents.join(', ') }} - {{ game.result }}, Score: {{ game.team1_score }}-{{ game.team2_score }}</p>
              </div>
            </div>
            <div v-else class="text-muted text-center">
              No recent games
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { useAuthStore } from '../stores/auth'

export default {
  name: 'ProfileView',
  setup() {
    const authStore = useAuthStore()
    return { authStore }
  },
  data() {
    return {
      userStats: {
        total_games: 15,
        total_wins: 9,
        total_losses: 6,
        win_rate: 60
      },
      recentGames: [
        {
          id: 1,
          opponents: ['Alice', 'Bob'],
          result: 'Win',
          team1_score: 501,
          team2_score: 480
        },
        {
          id: 2,
          opponents: ['Charlie', 'David'],
          result: 'Loss',
          team1_score: 450,
          team2_score: 501
        }
      ]
    }
  },
  methods: {
    formatDate(dateString) {
      const date = new Date(dateString)
      return date.toLocaleDateString()
    }
  }
}
</script>
