<template>
  <div class="container">
    <div class="text-center mb-4">
      <h1>Game Lobby</h1>
      <p>Find or create a game to start playing</p>
    </div>
    
    <!-- Create New Game -->
    <div class="card mb-4">
      <h2 class="mb-3">Create New Game</h2>
      <form @submit.prevent="createGame" class="row g-3">
        <div class="col-md-6">
          <label class="form-label">Game Type</label>
          <select v-model="newGame.type" class="form-select" required>
            <option value="belote">Belote Classic</option>
            <option value="coinche">Coinche</option>
          </select>
        </div>
        
        <div class="col-md-6">
          <label class="form-label">Target Score</label>
          <select v-model="newGame.targetScore" class="form-select">
            <option value="501">501</option>
            <option value="1000">1000</option>
          </select>
        </div>
        
        <div class="col-12">
          <button type="submit" class="btn btn-primary">Create Game</button>
        </div>
      </form>
    </div>
    
    <!-- Join Available Games -->
    <div class="card">
      <h2 class="mb-3">Available Games</h2>
      <div v-if="availableGames.length === 0" class="text-center py-4">
        <p>No games available right now. Create one!</p>
      </div>
      <div v-else class="list-group">
        <div v-for="game in availableGames" :key="game.id" class="list-group-item">
          <div class="d-flex justify-content-between align-items-center">
            <div>
              <h5>{{ game.gameType }}</h5>
              <p>Host: {{ game.hostUsername }} | Players: {{ game.players.length }}/4</p>
            </div>
            <button class="btn btn-secondary" @click="joinGame(game.id)">
              Join Game
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'GameLobbyView',
  data() {
    return {
      newGame: {
        type: 'belote',
        targetScore: 501,
        distribution: '3-2-3',
        maxPlayers: 4
      },
      availableGames: [
        { 
          id: 1, 
          gameType: 'Belote Classic', 
          hostUsername: 'Player1', 
          players: [
            { id: 1, username: 'Player1' },
            { id: 2, username: 'Player2' }
          ] 
        },
        { 
          id: 2, 
          gameType: 'Coinche', 
          hostUsername: 'Player3', 
          players: [
            { id: 3, username: 'Player3' }
          ] 
        }
      ]
    }
  },
  methods: {
    async createGame() {
      alert('Creating game: ' + this.newGame.type)
    },
    
    async joinGame(gameId) {
      alert('Joining game: ' + gameId)
    }
  }
}
</script>
