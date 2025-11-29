# MégaCoinche - Belote & Coinche Online

A modern online implementation of the classic French card games Belote and Coinche. This project uses a Go backend with Vue.js frontend in a monorepo structure.

## Features

- Real-time multiplayer support for Belote and Coinche
- Authentication with email/password and OAuth2
- WebSocket-based real-time gameplay
- AI bots for single-player mode and filling empty seats
- Responsive UI supporting mobile and desktop
- Full game history and statistics tracking
- Support for multiple game variants

## Tech Stack

- **Backend**: Go with Gin framework
- **Frontend**: Vue.js 3 with Vite
- **Database**: PostgreSQL
- **Cache**: Redis
- **Real-time**: WebSocket connections
- **Build Tool**: Make (for orchestration)

## Project Structure

```
monorepo-megacoinche/
├── backend/           # Go backend
│   ├── go.mod
│   ├── main.go
│   └── ... (Go source files)
├── frontend/          # Vue.js frontend
│   ├── package.json
│   ├── vite.config.js
│   ├── src/
│   └── ... (Vue source files)
├── Makefile           # Build orchestration
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21+
- Node.js 18+
- npm or pnpm
- PostgreSQL
- Redis

### Installation

1. Clone the repository
2. Install dependencies:

```bash
make install
```

3. Start development servers:

```bash
make dev
```

### Building

To build the project for production:

```bash
make build
```

### Running Tests

To run all tests:

```bash
make test
```

## Environment Variables

The application requires the following environment variables:

- DATABASE_URL: PostgreSQL connection string
- REDIS_URL: Redis connection string
- JWT_SECRET: Secret key for JWT tokens
- PORT: Backend server port (default: 8080)

## Development

The application is structured as a monorepo with two main components:

1. **Backend** (Go): 
   - Gin framework for HTTP handling
   - WebSocket connections for real-time gameplay
   - PostgreSQL for data persistence
   - Redis for caching and session management

2. **Frontend** (Vue.js):
   - Vue 3 composition API
   - Vite for fast development and builds
   - WebSocket communication for real-time updates
   - Tailwind CSS for responsive styling

## Game Rules

This implementation follows the official rules of Belote and Coinche with support for various game variants:

- Classical Belote
- Coinche (with and without announcements)
- Belote coinchée
- Variant rules (customizable)

The detailed rules are documented in the base-knowledge/ directory.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.
