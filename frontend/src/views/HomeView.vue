<template>
  <div class="container mt-4">
    <div class="text-center mb-4">
      <h1>Mégacoinche</h1>
      <p class="lead">The ultimate Belote and Coinche online experience</p>
    </div>
    
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card text-center">
          <div class="card-body">
            <h2>Welcome to Mégacoinche</h2>
            <p>Join or create games, play with friends, or against AI opponents.</p>
            
            <div class="mt-3">
              <router-link to="/login" class="btn btn-primary me-2">Login</router-link>
              <router-link to="/register" class="btn btn-secondary">Register</router-link>
            </div>
          </div>
        </div>
        
        <div class="card mt-4">
          <div class="card-body">
            <h3>About the Game</h3>
            <p>Belote and Coinche are traditional French card games played with 32-card decks. Play classic variants or challenge yourself with Coinche's bidding mechanics.</p>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'HomeView'
}
</script>
