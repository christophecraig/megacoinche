<template>
  <div class="container">
    <div class="text-center mb-4">
      <h1 class="display-4">MégaCoinche</h1>
      <p class="lead">The ultimate Belote and Coinche online experience</p>
    </div>
    
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card text-center mb-4">
          <div class="card-body">
            <h2>About the Game</h2>
            <p>Belote and Coinche are traditional French card games played with 32-card decks. Join or create games to play with friends or AI opponents.</p>
          </div>
        </div>
        
        <div class="card text-center">
          <div class="card-body">
            <h3>Ready to Play?</h3>
            <p>Log in to join a game or register for a new account.</p>
            <div class="d-flex justify-content-center gap-3 mt-3">
              <router-link to="/login" class="btn btn-primary">Login</router-link>
              <router-link to="/register" class="btn btn-secondary">Register</router-link>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: "HomeView"
}
</script>
