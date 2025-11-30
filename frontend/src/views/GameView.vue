<template>
  <div class="container-fluid">
    <div class="text-center mb-3">
      <h1>Game Room #{{ $route.params.id }}</h1>
      <p>Status: {{ gameStatus }}</p>
    </div>
    
    <div class="row">
      <!-- North Player (Opponent) -->
      <div class="col-12 text-center mb-4">
        <div class="player-info player-seat north">
          <h4>{{ players[0] ? players[0].username : 'Waiting...' }}</h4>
          <p>Team: {{ players[0] ? players[0].team : '?' }}</p>
          <div class="card-count">{{ players[0] ? players[0].hand?.length : 0 }} cards</div>
        </div>
      </div>
    </div>
    
    <div class="row align-items-center" style="min-height: 400px;">
      <!-- West Player (Opponent) -->
      <div class="col-3">
        <div class="player-info player-seat west">
          <h4>{{ players[3] ? players[3].username : 'Waiting...' }}</h4>
          <p>Team: {{ players[3] ? players[3].team : '?' }}</p>
          <div class="card-count">{{ players[3] ? players[3].hand?.length : 0 }} cards</div>
        </div>
      </div>
      
      <!-- Center Game Area -->
      <div class="col-6">
        <div class="game-board">
          <!-- Trick Area -->
          <div class="trick-area mb-4">
            <div v-if="currentTrick && currentTrick.cards && currentTrick.cards.length > 0">
              <h4>Current Trick</h4>
              <div class="current-cards row">
                <div v-for="(card, index) in currentTrick.cards" :key="index" class="col-3 played-card">
                  {{ card.rank }} of {{ card.suit }}
                </div>
              </div>
            </div>
            <div v-else class="text-center">
              <p>Waiting for cards to be played...</p>
            </div>
          </div>
          
          <!-- Your Hand -->
          <div class="hand-area">
            <h4>Your Cards</h4>
            <div class="player-hand d-flex justify-content-center gap-2">
              <div 
                v-for="(card, index) in currentUserHand" 
                :key="index" 
                class="card-display"
                @click="playCard(card)"
              >
                {{ card.rank }} of {{ card.suit }}
              </div>
            </div>
          </div>
        </div>
      </div>
      
      <!-- East Player (Opponent) -->
      <div class="col-3">
        <div class="player-info player-seat east">
          <h4>{{ players[1] ? players[1].username : 'Waiting...' }}</h4>
          <p>Team: {{ players[1] ? players[1].team : '?' }}</p>
          <div class="card-count">{{ players[1] ? players[1].hand?.length : 0 }} cards</div>
        </div>
      </div>
    </div>
    
    <div class="row">
      <div class="col-12 text-center mt-4">
        <!-- South Player (User) -->
        <div class="player-info player-seat south">
          <h4>{{ authStore.user?.username || 'You' }}</h4>
          <p>Your Team: {{ currentUserTeam || '?' }}</p>
          <button 
            v-if="gameStatus === 'waiting'"
            @click="startGame"
            class="btn btn-primary"
          >
            Start Game
          </button>
          <p v-else-if="isCurrentTurn">
            Your Turn to Play!
          </p>
        </div>
      </div>
    </div>
    
    <!-- Game Controls -->
    <div class="row mt-3">
      <div class="col-12">
        <div class="game-controls d-flex justify-content-center gap-2">
          <button class="btn btn-secondary" @click="showAnnouncements = !showAnnouncements">
            Announcements
          </button>
          <button class="btn btn-secondary" @click="showChat = !showChat">
            Chat
          </button>
          <button class="btn btn-warning" @click="leaveGame">
            Leave Game
          </button>
        </div>
      </div>
    </div>
    
    <!-- Announcements Panel -->
    <div v-if="showAnnouncements" class="card mt-3">
      <div class="card-header">
        <h4>Announcements</h4>
      </div>
      <div class="card-body">
        <div v-for="announcement in gameAnnouncements" :key="announcement.id" class="announcement-item">
          {{ announcement.message }} by {{ announcement.playerUsername }}
        </div>
        <div v-if="gameAnnouncements.length === 0" class="text-muted text-center">
          No announcements yet
        </div>
      </div>
    </div>
    
    <!-- Chat Panel -->
    <div v-if="showChat" class="card mt-3">
      <div class="card-header">
        <h4>Game Chat</h4>
      </div>
      <div class="card-body">
        <div class="chat-messages">
          <div v-for="message in gameChatMessages" :key="message.id" class="chat-message">
            <strong>{{ message.username }}:</strong> {{ message.text }}
          </div>
        </div>
        <form @submit.prevent="sendMessage" class="mt-2">
          <div class="input-group">
            <input 
              v-model="chatMessage" 
              type="text" 
              class="form-control" 
              placeholder="Type a message..."
              required
            >
            <button type="submit" class="btn btn-primary">Send</button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script>
import { useAuthStore } from '../stores/auth'

export default {
  name: 'GameView',
  setup() {
    const authStore = useAuthStore()
    return { authStore }
  },
  data() {
    return {
      gameStatus: 'waiting',
      gameId: this.$route.params.id,
      players: [],
      currentTrick: null,
      showAnnouncements: false,
      showChat: true,
      chatMessage: '',
      gameAnnouncements: [],
      gameChatMessages: [],
      currentUserTeam: 1
    }
  },
  computed: {
    currentUserHand() {
      // In a real implementation, this would be dynamic based on game state
      return [
        { rank: 'A', suit: 'hearts', value: 11 },
        { rank: 'K', suit: 'spades', value: 4 },
        { rank: '10', suit: 'diamonds', value: 10 },
        { rank: 'J', suit: 'clubs', value: 2 },
        { rank: 'Q', suit: 'hearts', value: 3 }
      ]
    },
    isCurrentTurn() {
      // Placeholder: in a real implementation, this would check if it's the current user's turn
      return Math.random() > 0.5
    }
  },
  methods: {
    async startGame() {
      this.gameStatus = 'in_progress'
      alert('Game started!')
    },
    
    playCard(card) {
      alert('Playing card: ' + card.rank + ' of ' + card.suit)
    },
    
    async sendMessage() {
      if (this.chatMessage.trim()) {
        // In real implementation, send to server via WebSocket
        console.log('Sending message:', this.chatMessage)
        // Add to local chat
        this.gameChatMessages.push({
          id: Date.now(),
          username: this.authStore.user?.username || 'You',
          text: this.chatMessage,
          timestamp: new Date()
        })
        this.chatMessage = ''
      }
    },
    
    async leaveGame() {
      if (confirm('Are you sure you want to leave the game?')) {
        this.$router.push('/lobby')
      }
    }
  },
  mounted() {
    // In a real implementation, this would connect to WebSocket and join game
    console.log('Joined game with ID:', this.gameId)
  }
}
</script>
