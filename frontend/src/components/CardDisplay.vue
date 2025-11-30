<template>
  <div class=.card-display" 
       :class="{ 'selected': isSelected, 'face-down': isFaceDown }" 
       @click="handleClick"
       :style="{ width: width, height: height }">
    <img v-if="!isFaceDown" 
         :src="cardSrc" 
         :alt="card.rank + ' of ' + card.suit" 
         class="card-image" />
    <img v-else 
         :src="cardBackSrc" 
         alt="Card back" 
         class="card-image" />
  </div>
</template>

<script>
// Dynamically import all card images
// Hearts
import Card7Hearts from '@/assets/cards/hearts/7_hearts.svg'
import Card8Hearts from '@/assets/cards/hearts/8_hearts.svg'
import Card9Hearts from '@/assets/cards/hearts/9_hearts.svg'
import Card10Hearts from '@/assets/cards/hearts/10_hearts.svg'
import CardJHearts from '@/assets/cards/hearts/J_hearts.svg'
import CardQHearts from '@/assets/cards/hearts/Q_hearts.svg'
import CardKHearts from '@/assets/cards/hearts/K_hearts.svg'
import CardAHearts from '@/assets/cards/hearts/A_hearts.svg'

// Diamonds
import Card7Diamonds from '@/assets/cards/diamonds/7_diamonds.svg'
import Card8Diamonds from '@/assets/cards/diamonds/8_diamonds.svg'
import Card9Diamonds from '@/assets/cards/diamonds/9_diamonds.svg'
import Card10Diamonds from '@/assets/cards/diamonds/10_diamonds.svg'
import CardJDiamonds from '@/assets/cards/diamonds/J_diamonds.svg'
import CardQDiamonds from '@/assets/cards/diamonds/Q_diamonds.svg'
import CardKDiamonds from '@/assets/cards/diamonds/K_diamonds.svg'
import CardADiamonds from '@/assets/cards/diamonds/A_diamonds.svg'

// Clubs
import Card7Clubs from '@/assets/cards/clubs/7_clubs.svg'
import Card8Clubs from '@/assets/cards/clubs/8_clubs.svg'
import Card9Clubs from '@/assets/cards/clubs/9_clubs.svg'
import Card10Clubs from '@/assets/cards/clubs/10_clubs.svg'
import CardJClubs from '@/assets/cards/clubs/J_clubs.svg'
import CardQClubs from '@/assets/cards/clubs/Q_clubs.svg'
import CardKClubs from '@/assets/cards/clubs/K_clubs.svg'
import CardAClubs from '@/assets/cards/clubs/A_clubs.svg'

// Spades
import Card7Spades from '@/assets/cards/spades/7_spades.svg'
import Card8Spades from '@/assets/cards/spades/8_spades.svg'
import Card9Spades from '@/assets/cards/spades/9_spades.svg'
import Card10Spades from '@/assets/cards/spades/10_spades.svg'
import CardJSpades from '@/assets/cards/spades/J_spades.svg'
import CardQSpades from '@/assets/cards/spades/Q_spades.svg'
import CardKSpades from '@/assets/cards/spades/K_spades.svg'
import CardASpades from '@/assets/cards/spades/A_spades.svg'

// Card back
import CardBack from '@/assets/cards/back.svg'

export default {
  name: 'CardDisplay',
  props: {
    card: {
      type: Object,
      required: true,
      validator(value) {
        return ['hearts', 'diamonds', 'clubs', 'spades'].includes(value.suit) &&
               ['7', '8', '9', '10', 'J', 'Q', 'K', 'A'].includes(value.rank)
      }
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
  computed:{
    width(){
      return this.width
    },
    height(){
      return this.height
    },
    cardBackSrc: {
    width() {
      return this.width
    },
    height() {
      return this.height
    },
    cardBackSrc() {
      return CardBack
    },
    cardSrc() {
      // Map suit and rank to the appropriate import
      const cardMap = {
        'hearts': {
          '7': Card7Hearts,
          '8': Card8Hearts,
          '9': Card9Hearts,
          '10': Card10Hearts,
          'J': CardJHearts,
          'Q': CardQHearts,
          'K': CardKHearts,
          'A': CardAHearts
        },
        'diamonds': {
          '7': Card7Diamonds,
          '8': Card8Diamonds,
          '9': Card9Diamonds,
          '10': Card10Diamonds,
          'J': CardJDiamonds,
          'Q': CardQDiamonds,
          'K': CardKDiamonds,
          'A': CardADiamonds
        },
        'clubs': {
          '7': Card7Clubs,
          '8': Card8Clubs,
          '9': Card9Clubs,
          '10': Card10Clubs,
          'J': CardJClubs,
          'Q': CardQClubs,
          'K': CardKClubs,
          'A': CardAClubs
        },
        'spades': {
          '7': Card7Spades,
          '8': Card8Spades,
          '9': Card9Spades,
          '10': Card10Spades,
          'J': CardJSpades,
          'Q': CardQSpades,
          'K': CardKSpades,
          'A': CardASpades
        }
      }
      
      return cardMap[this.card.suit][this.card.rank]
    }
  },
  methods: {
    handleClick() {
      if (!this.isFaceDown) {
        this.('card-click', this.card)
      }
    }
  }
}
</script>

<style scoped>
.card-display {
  position: relative;
  display: inline-block;
  cursor: pointer;
  transition: all 0.2s ease;
  user-select: none;
}

.card-display:hover {
  transform: translateY(-5px);
}

.card-display.selected {
  transform: translateY(-10px);
  outline: 2px solid #4CAF50;
  outline-offset: 2px;
}

.card-image {
  width: 100%;
  height: 100%;
  object-fit: contain;
  border-radius: 6px;
  box-shadow: 0 4px 8px rgba(0,0,0,0.2);
}
</style>
