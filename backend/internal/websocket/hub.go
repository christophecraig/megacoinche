package websocket

import (
	encoding/json
	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer (in bytes)
	maxMessageSize = 1024
)

// Client represents a single WebSocket connection
type Client struct {
	hub *Hub

	// The actual WebSocket connection
	conn *websocket.Conn

	// Buffered channel of outbound messages
	send chan []byte

	// User information
	userID   uint
	gameID   uint
	username string
}

// Hub maintains the set of active clients and broadcasts messages to them
type Hub struct {
	// Registered clients
	clients map[*Client]bool

	// Inbound messages from the clients
	broadcast chan []byte

	// Register requests from the clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Game service for game operations
	gameService *services.GameService

	// Mutex for thread-safe operations on clients
	mu sync.RWMutex
}

// Upgrader specifies the upgrader for upgrading HTTP connections to WebSocket
var Upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from any origin for development
		// In production, you should check the origin
		return true
	},
}

// NewHub creates a new hub instance
func NewHub(gameService *services.GameService) *Hub {
	return &Hub{
		broadcast:   make(chan []byte),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		clients:     make(map[*Client]bool),
		gameService: gameService,
	}
}

// ServeWs handles websocket requests from clients
func ServeWs(hub *Hub, c *gin.Context, userID uint, username string) {
	conn, err := Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256), // Buffer up to 256 messages
		userID:   userID,
		username: username,
	}
	client.hub.register <- client

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { 
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		// Parse the incoming message to determine the action
		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			
			// Send error response back to client
			errorMsg := ResponseMessage{
				Type: "error",
				Payload: map[string]string{
					"message": "Invalid message format",
				},
				Timestamp: time.Now(),
			}
			c.sendResponse(errorMsg)
			continue
		}

		// Process the message based on its type
		switch msg.Type {
		case "join_game":
			c.handleJoinGame(msg.Data)
		case "play_card":
			c.handlePlayCard(msg.Data)
		case "chat_message":
			c.handleChatMessage(msg.Data)
		case "ready_up":
			c.handleReadyUp(msg.Data)
		case "start_game":
			c.handleStartGame(msg.Data)
		case "bid_action":
			c.handleBidAction(msg.Data)
		case "leave_game":
			c.handleLeaveGame(msg.Data)
		default:
			log.Printf("Unknown message type: %s", msg.Type)
			errorMsg := ResponseMessage{
				Type: "error",
				Payload: map[string]string{
					"message": "Unknown message type: " + msg.Type,
				},
				Timestamp: time.Now(),
			}
			c.sendResponse(errorMsg)
		}
	}
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// The hub closed the channel.
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued chat messages to the current websocket message.
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(newline)
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// sendResponse sends a response message to the client
func (c *Client) sendResponse(response ResponseMessage) {
	jsonMessage, err := json.Marshal(response)
	if err != nil {
		log.Printf("Error marshaling response: %v", err)
		return
	}
	select {
	case c.send <- jsonMessage:
	case <-time.After(writeWait):
		// Timeout sending message
	}
}

// handleJoinGame handles a player joining a game
func (c *Client) handleJoinGame(data interface{}) {
	// Extract game ID from the data
	gameData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid join game data format")
		return
	}

	gameIDFloat, ok := gameData["game_id"].(float64) // JSON numbers come as float64
	if !ok {
		log.Printf("Invalid game ID in join game data")
		return
	}
	gameID := uint(gameIDFloat)

	// Assign game ID to client
	c.gameID = gameID

	// Add player to game through the game service
	err := c.hub.gameService.JoinGame(gameID, c.userID, 0) // seat number will be assigned automatically
	if err != nil {
		log.Printf("Error joining game: %v", err)
		c.sendResponse(ResponseMessage{
			Type: "error",
			Payload: map[string]string{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Notify all players in the game about the new player
	response := ResponseMessage{
		Type: "player_joined",
		Payload: map[string]interface{}{
			"user_id":   c.userID,
			"username":  c.username,
			"game_id":   gameID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handlePlayCard handles a player playing a card
func (c *Client) handlePlayCard(data interface{}) {
	// Extract card information
	cardData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid play card data format")
		return
	}

	gameIDFloat, ok := cardData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in play card data")
		return
	}
	gameID := uint(gameIDFloat)

	cardInfo, ok := cardData["card"].(map[string]interface{})
	if !ok {
		log.Printf("Invalid card format in play card data")
		return
	}

	suit, ok := cardInfo["suit"].(string)
	if !ok {
		log.Printf("Invalid card suit in play card data")
		return
	}
	
	rank, ok := cardInfo["rank"].(string)
	if !ok {
		log.Printf("Invalid card rank in play card data")
		return
	}

	// Create the card
	card := models.Card{
		Suit:  suit,
		Rank:  rank,
		Value: 0, // Value will be calculated based on game state
	}

	// Play the card through the game service
	err := c.hub.gameService.PlayCard(gameID, c.userID, card)
	if err != nil {
		log.Printf("Error playing card: %v", err)
		c.sendResponse(ResponseMessage{
			Type: "error",
			Payload: map[string]string{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Notify all players in the game about the played card
	response := ResponseMessage{
		Type: "card_played",
		Payload: map[string]interface{}{
			"card":       card,
			"user_id":    c.userID,
			"username":   c.username,
			"game_id":    gameID,
			"timestamp":  time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handleChatMessage handles a chat message
func (c *Client) handleChatMessage(data interface{}) {
	// Extract message information
	msgData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid chat message data format")
		return
	}

	gameIDFloat, ok := msgData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in chat message data")
		return
	}
	gameID := uint(gameIDFloat)

	msg, ok := msgData["message"].(string)
	if !ok {
		log.Printf("Invalid message in chat message data")
		return
	}

	// Create the response with the chat message
	response := ResponseMessage{
		Type: "chat_message",
		Payload: map[string]interface{}{
			"message":   msg,
			"user_id":   c.userID,
			"username":  c.username,
			"game_id":   gameID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handleReadyUp handles a player becoming ready
func (c *Client) handleReadyUp(data interface{}) {
	// Extract game ID
	gameData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid ready up data format")
		return
	}

	gameIDFloat, ok := gameData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in ready up data")
		return
	}
	gameID := uint(gameIDFloat)

	// Notify all players in the game that someone is ready
	response := ResponseMessage{
		Type: "player_ready",
		Payload: map[string]interface{}{
			"user_id":   c.userID,
			"username":  c.username,
			"game_id":   gameID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handleStartGame handles a request to start the game
func (c *Client) handleStartGame(data interface{}) {
	// Extract game ID
	gameData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid start game data format")
		return
	}

	gameIDFloat, ok := gameData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in start game data")
		return
	}
	gameID := uint(gameIDFloat)

	// Start the game through the service
	err := c.hub.gameService.StartGame(gameID)
	if err != nil {
		log.Printf("Error starting game: %v", err)
		c.sendResponse(ResponseMessage{
			Type: "error",
			Payload: map[string]string{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Deal cards to players
	err = c.hub.gameService.DealCards(gameID)
	if err != nil {
		log.Printf("Error dealing cards: %v", err)
		c.sendResponse(ResponseMessage{
			Type: "error",
			Payload: map[string]string{
				"message": err.Error(),
			},
			Timestamp: time.Now(),
		})
		return
	}

	// Notify all players that the game has started
	response := ResponseMessage{
		Type: "game_started",
		Payload: map[string]interface{}{
			"game_id":   gameID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handleBidAction handles a bid action in coinche
func (c *Client) handleBidAction(data interface{}) {
	// Extract bid information
	bidData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid bid action data format")
		return
	}

	gameIDFloat, ok := bidData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in bid action data")
		return
	}
	gameID := uint(gameIDFloat)

	// Extract bid details
	bidAmount, exists := bidData["amount"]
	if !exists {
		log.Printf("Missing bid amount in bid action data")
		return
	}

	bidSuit, exists := bidData["suit"]
	if !exists {
		log.Printf("Missing bid suit in bid action data")
		return
	}

	// Notify all players about the bid
	response := ResponseMessage{
		Type: "bid_made",
		Payload: map[string]interface{}{
			"user_id":   c.userID,
			"username":  c.username,
			"game_id":   gameID,
			"bid": map[string]interface{}{
				"amount": bidAmount,
				"suit":   bidSuit,
			},
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
}

// handleLeaveGame handles a player leaving a game
func (c *Client) handleLeaveGame(data interface{}) {
	// Extract game ID
	gameData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid leave game data format")
		return
	}

	gameIDFloat, ok := gameData["game_id"].(float64)
	if !ok {
		log.Printf("Invalid game ID in leave game data")
		return
	}
	gameID := uint(gameIDFloat)

	// Notify all players in the game that someone left
	response := ResponseMessage{
		Type: "player_left",
		Payload: map[string]interface{}{
			"user_id":   c.userID,
			"username":  c.username,
			"game_id":   gameID,
			"timestamp": time.Now(),
		},
		Timestamp: time.Now(),
	}

	c.hub.BroadcastToGame(gameID, response)
	
	// Reset client's game ID
	c.gameID = 0
}

// Message represents a message sent from the client to the server
type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

// ResponseMessage represents a message sent from the server to the client
type ResponseMessage struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
}

// GameAction represents a game-specific action
type GameAction struct {
	ActionType string      `json:"action_type"`
	GameID     uint        `json:"game_id"`
	UserID     uint        `json:"user_id"`
	Data       interface{} `json:"data"`
}

// Run starts the hub and manages WebSocket connections
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// BroadcastToGame sends a message to all clients in a specific game
func (h *Hub) BroadcastToGame(gameID uint, message ResponseMessage) {
	jsonMessage, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if client.gameID == gameID {
			select {
			case client.send <- jsonMessage:
			default:
				close(client.send)
				delete(h.clients, client)
			}
		}
	}
}

// SendToUser sends a message to a specific user
func (h *Hub) SendToUser(userID uint, message ResponseMessage) {
	jsonMessage, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshaling message: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		if client.userID == userID {
			select {
			case client.send <- jsonMessage:
			default:
				close(client.send)
				delete(h.clients, client)
			}
			break
		}
	}
}

var newline = []byte{"\n"}

