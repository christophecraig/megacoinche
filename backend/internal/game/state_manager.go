package game

import (
	"errors"
	"sync"
)

// GameManager manages active game states
// This is a simplified manager that doesn't duplicate the GameState structure
type GameManager struct {
	activeGames map[uint]*GameState
	mutex       sync.RWMutex
}

// NewGameManager creates a new game manager instance
func NewGameManager() *GameManager {
	return &GameManager{
		activeGames: make(map[uint]*GameState),
	}
}

// AddGame adds a new game to the manager
func (gm *GameManager) AddGame(gameID uint, gameState *GameState) error {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()

	if _, exists := gm.activeGames[gameID]; exists {
		return errors.New("game already exists in manager")
	}

	gm.activeGames[gameID] = gameState
	return nil
}

// GetGame retrieves a game from the manager
func (gm *GameManager) GetGame(gameID uint) (*GameState, error) {
	gm.mutex.RLock()
	defer gm.mutex.RUnlock()

	game, exists := gm.activeGames[gameID]
	if !exists {
		return nil, errors.New("game not found in manager")
	}

	return game, nil
}

// RemoveGame removes a game from the manager
func (gm *GameManager) RemoveGame(gameID uint) error {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()

	if _, exists := gm.activeGames[gameID]; !exists {
		return errors.New("game not found in manager")
	}

	delete(gm.activeGames, gameID)
	return nil
}

// UpdateGame updates a game's state
func (gm *GameManager) UpdateGame(gameID uint, gameState *GameState) error {
	gm.mutex.Lock()
	defer gm.mutex.Unlock()

	if _, exists := gm.activeGames[gameID]; !exists {
		return errors.New("game not found in manager")
	}

	gm.activeGames[gameID] = gameState
	return nil
}

