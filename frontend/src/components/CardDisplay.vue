<template>
  <div 
    class="card-container" 
    :class="{ 'selected': isSelected, 'face-down': isFaceDown }" 
    :style="{ width: width, height: height }" 
    @click="handleClick"
  >
    <div v-if="!isFaceDown" class="card-face d-flex flex-column justify-content-center align-items-center">
      <div class="card-rank fs-4">{{ card.rank }}</div>
      <div class="card-suit" :class="getSuitClass(card.suit)">{{ getSuitSymbol(card.suit) }}</div>
      <div class="card-rank fs-4">{{ card.rank }}</div>
    </div>
    <div v-else class="card-back d-flex justify-content-center align-items-center">
      <div class="back-pattern">?</div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'CardDisplay',
  props: {
    card: {
      type: Object,
      required: true,
      default: () => ({ 
        suit: 'hearts', 
        rank: 'A', 
        value: 11 
      }),
    },
    isSelected: {
      type: Boolean,
      default: false
    },
    isFaceDown: {
      type: Boolean,
      default: false
    },
    width: {
      type: String,
      default: '60px'
    },
    height: {
      type: String,
      default: '90px'
    }
  },
  emits: ['card-click'],
  methods: {
    handleClick() {
      if (!this.isFaceDown) {
        this.('card-click', this.card)
      }
    },
    getSuitSymbol(suit) {
      switch(suit) {
        case 'hearts': return '♥'
        case 'diamonds': return '♦'
        case 'clubs': return '♣'
        case 'spades': return '♠'
        default: return '?'
      }
    },
    getSuitClass(suit) {
      switch(suit) {
        case 'hearts': return 'text-danger'
        case 'diamonds': return 'text-danger'
        case 'clubs': return 'text-dark'
        case 'spades': return 'text-dark'
        default: return 'text-dark'
      }
    }
  }
}
</script>

<style scoped>
.card-container {
  position: relative;
  display: inline-block;
  cursor: pointer;
  transition: all 0.2s ease;
  user-select: none;
  background: white;
  border: 2px solid #333;
  border-radius: 8px;
  box-shadow: 0 4px 8px rgba(0,0,0,0.2);
}

.card-container:hover {
  transform: translateY(-5px);
}

.card-container.selected {
  transform: translateY(-10px);
  outline: 2px solid #4CAF50;
  outline-offset: 2px;
}

.card-container.face-down {
  cursor: default;
}

.card-face {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  padding: 5px;
}

.card-back {
  width: 100%;
  height: 100%;
  background: linear-gradient(45deg, #3a7bd5, #00d2ff);
  border-radius: 8px;
  color: white;
  font-weight: bold;
  display: flex;
  justify-content: center;
  align-items: center;
}

.back-pattern {
  font-size: 24px;
  opacity: 0.8;
}

.text-danger {
  color: #dc3545 !important;
}

.text-dark {
  color: #212529 !important;
}
</style>
