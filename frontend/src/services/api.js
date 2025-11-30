// services/api.js

// Base API configuration
const API_BASE_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

// Helper function to get the authorization header
function getAuthHeader() {
  const token = localStorage.getItem("token");
  if (token) {
    return { Authorization: "Bearer " + token };
  }
  return {};
}

// Authentication API functions
const authAPI = {
  // Register a new user
  async register(userData) {
    try {
      const response = await fetch(API_BASE_URL + "/auth/register", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(userData),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Registration failed");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Login user
  async login(credentials) {
    try {
      const response = await fetch(API_BASE_URL + "/auth/login", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify(credentials),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Login failed");
      }

      const data = await response.json();
      // Store token in localStorage
      if (data.token) {
        localStorage.setItem("token", data.token);
      }
      return data;
    } catch (error) {
      throw error;
    }
  },

  // Get current user profile
  async getProfile() {
    try {
      const response = await fetch(API_BASE_URL + "/profile", {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          ...getAuthHeader(),
        },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to get profile");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Logout user (client-side only)
  logout() {
    localStorage.removeItem("token");
  },
};

// Game API functions
const gameAPI = {
  // Create a new game
  async createGame(gameData) {
    try {
      const response = await fetch(API_BASE_URL + "/games", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          ...getAuthHeader(),
        },
        body: JSON.stringify(gameData),
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to create game");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Get available games
  async getAvailableGames() {
    try {
      const response = await fetch(API_BASE_URL + "/games", {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          ...getAuthHeader(),
        },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to get available games");
      }

      const data = await response.json();
      return data.games; // Assuming games are returned in a 'games' array
    } catch (error) {
      throw error;
    }
  },

  // Join a game
  async joinGame(gameId) {
    try {
      const response = await fetch(
        API_BASE_URL + "/games/" + gameId + "/join",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            ...getAuthHeader(),
          },
          body: JSON.stringify({}),
        },
      );

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to join game");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Get a specific game
  async getGame(gameId) {
    try {
      const response = await fetch(API_BASE_URL + "/games/" + gameId, {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
          ...getAuthHeader(),
        },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to get game");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Start a game
  async startGame(gameId) {
    try {
      const response = await fetch(
        API_BASE_URL + "/games/" + gameId + "/start",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            ...getAuthHeader(),
          },
        },
      );

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to start game");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },

  // Play a card in a game
  async playCard(gameId, cardData) {
    try {
      const response = await fetch(
        API_BASE_URL + "/games/" + gameId + "/play-card",
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            ...getAuthHeader(),
          },
          body: JSON.stringify(cardData),
        },
      );

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.message || "Failed to play card");
      }

      return await response.json();
    } catch (error) {
      throw error;
    }
  },
};

// WebSocket connection
const wsAPI = {
  connect(onMessage, onError, onClose) {
    const token = localStorage.getItem("token");
    const wsUrl = process.env.VUE_APP_WS_URL || "ws://localhost:8080/ws";
    const authWsUrl = wsUrl + "?token=" + token;

    const ws = new WebSocket(authWsUrl);

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data);
      onMessage(data);
    };

    ws.onerror = (event) => {
      if (onError) onError(event);
    };

    ws.onclose = (event) => {
      if (onClose) onClose(event);
    };

    return ws;
  },
};

// Export API service
export const API = {
  auth: authAPI,
  game: gameAPI,
  ws: wsAPI,
};
