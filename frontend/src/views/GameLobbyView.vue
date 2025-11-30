<template>
  <div class="container">
    <div class="text-center mb-4">
      <h1>Game Lobby</h1>
      <p>Find or create a game to start playing</p>
    </div>
    
    <!-- Create New Game -->
    <div class="row mb-4">
      <div class="col-12">
        <div class="card">
          <div class="card-header">
            <h2>Create New Game</h2>
          </div>
          <div class="card-body">
            <form @submit.prevent="createGame">
              <div class="row">
                <div class="col-md-6">
                  <label for="gameType" class="form-label">Game Type</label>
                  <select 
                    id="gameType" 
                    v-model="newGame.type" 
                    class="form-select" 
                    required
                  >
                    <option value="belote">Belote Classic</option>
                    <option value="coinche">Coinche</option>
                    <option value="modern_coinche">Modern Coinche</option>
                  </select>
                </div>
                
                <div class="col-md-6">
                  <label for="targetScore" class="form-label">Target Score</label>
                  <select id="targetScore" v-model="newGame.targetScore" class="form-select">
                    <option value="501">501</option>
                    <option value="1000">1000</option>
                    <option value="1501">1501</option>
                  </select>
                </div>
                
                <div class="col-md-6 mt-3">
                  <label for="distribution" class="form-label">Distribution Pattern</label>
                  <select id="distribution" v-model="newGame.distributionPattern" class="form-select">
                    <option value="3-2-3">3-2-3 Cards</option>
                    <option value="2-3-3">2-3-3 Cards</option>
                    <option value="3-3-2">3-3-2 Cards</option>
                  </select>
                </div>
                
                <div class="col-md-6 mt-3">
                  <div class="form-check">
                    <input id="privateGame" v-model="newGame.isPrivate" class="form-check-input" type="checkbox">
                    <label class="form-check-label" for="privateGame">Private Game (Requires Password)</label>
                  </div>
                </div>
                
                <div v-if="newGame.isPrivate" class="col-md-6 mt-3">
                  <label for="gamePassword" class="form-label">Game Password</label>
                  <input 
                    id="gamePassword"
                    v-model="newGame.password" 
                    type="password" 
                    class="form-control"
                  >
                </div>
                
                <div class="col-12 mt-4">
                  <button type="submit" class="btn btn-primary">Create Game</button>
                </div>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Available Games -->
    <div class="row">
      <div class="col-12">
        <div class="card">
          <div class="card-header">
            <h2>Available Games</h2>
          </div>
          <div class="card-body">
            <div v-if="availableGames.length === 0" class="text-center py-4">
              <p>No games available. Create one!</p>
            </div>
            
            <div v-else class="row">
              <div 
                v-for="game in availableGames" 
                :key="game.id" 
                class="col-md-4 mb-3" 
              >
                <div class="card game-item">
                  <div class="card-body">
                    <h5 class="card-title">{{ game.gameType }}</h5>
                    <p class="card-text">
                      Host: {{ game.hostUsername }}<br>
                      Players: {{ game.players.length }}/{{ game.maxPlayers }}<br>
                      Target: {{ game.settings.target_score || game.targetScore }}
                    </p>
                    
                    <button 
                      class="btn btn-success" 
                      @click="joinGame(game.id)"
                      :disabled="game.players.length >= game.maxPlayers"
                    >
                      Join Game
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { useAuthStore } from '../stores/auth'
import { useRouter } from 'vue-router'
import { API } from '../services/api'

export default {
  name: 'GameLobbyView',
  setup() {
    const authStore = useAuthStore()
    const router = useRouter()
    
    return { authStore, router }
  },
  data() {
    return {
      newGame: {
        type: 'belote',
        targetScore: 501,
        distributionPattern: '3-2-3',
        isPrivate: false,
        password: ''
      },
      availableGames: []
    }
  },
  async mounted() {
    // Check if user is authenticated
    const token = localStorage.getItem('token')
    if (!token) {
      this.router.push('/login')
      return
    }
    
    await this.loadAvailableGames()
  },
  methods: {
    async createGame() {
      try {
        const gameData = {
          gameType: this.newGame.type,
          targetScore: parseInt(this.newGame.targetScore),
          maxPlayers: 4,
          minPlayers: 4,
          password: this.newGame.isPrivate ? this.newGame.password : '',
          settings: {
            distribution_pattern: this.newGame.distributionPattern,
            target_score: parseInt(this.newGame.targetScore),
            allow_coinche_in_belote: this.newGame.type === 'coinche' || this.newGame.type === 'modern_coinche',
            allow_announcements: true
          }
        }
        
        const response = await API.game.createGame(gameData)
        this.router.push('/game/' + response.id)
      } catch (error) {
        alert('Error creating game: ' + error.message)
      }
    },
    
    async joinGame(gameId) {
      try {
        await API.game.joinGame(gameId)
        this.router.push('/game/' + gameId)
      } catch (error) {
        alert('Error joining game: ' + error.message)
      }
    },
    
    async loadAvailableGames() {
      try {
        this.availableGames = await API.game.getAvailableGames()
      } catch (error) {
        console.error('Error loading games:', error)
        if (error.message.includes('401')) {
          this.router.push('/login')
        }
      }
    }
  }
}
</script>

<style scoped>
.game-item {
  border-left: 4px solid #4CAF50;
}
</style>
