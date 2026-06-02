# Gyroskop Bot

[![Build and Push Docker Image](https://github.com/tionis/gyroskop/actions/workflows/docker-build.yml/badge.svg)](https://github.com/tionis/gyroskop/actions/workflows/docker-build.yml)
[![Test](https://github.com/tionis/gyroskop/actions/workflows/test.yml/badge.svg)](https://github.com/tionis/gyroskop/actions/workflows/test.yml)

A Telegram bot for coordinating food orders in groups with time-based ordering.

## Features

- Time-based ordering with configurable deadlines
- Custom food types with arbitrary options (Pizza, Gyros, Burger, etc.)
- Fuzzy matching for natural language orders
- Inline button support for quick ordering
- PostgreSQL storage
- Group-only operation
- Automatic summary at deadline

## Usage

### Command Format

Commands use comma-separated syntax:
```
/gyroskop [time], [name], option1, option2, ...
```

All parameters are optional. Time and name must be separated by commas.

Group defaults use comma-separated options:
```
/default [option1], [option2], ...
```

### Creating Orders

```
/gyroskop                                             # Default: Gyros for 15min
/gyroskop 30min                                       # Custom duration
/gyroskop 17:00                                       # Until specific time (Berlin timezone)
/gyroskop Pizza, Margherita, Salami                   # Custom food type
/gyroskop 17:00, Burger, Chicken, Other Meat          # Full customization
/gyroskop 10min, Döner, Fleisch, Vegetarisch          # 10 minutes with custom options
```

### Group Defaults

```
/default                                             # Show this group's default options
/default Chicken, Other Meat, Vegetarian             # Set this group's default options
/default reset                                       # Reset to the bot-wide default options
```

When no custom options are provided, `/gyroskop` uses the group's configured defaults.

Time formats supported:
- Duration: `30min`, `1h`, `2h`, `45min`
- Absolute time: `17:00`, `12:30` (HH:MM in Berlin timezone)
- Default: 15 minutes if not specified

### Placing Orders

Place orders via text with fuzzy matching:
```
2 chicken              # Orders 2x Chicken
3 vegetarian           # Orders 3x Vegetarian
2 meat, 3 veg          # Multiple items in one line
2 ch                   # Prefix matching works
```

Or use inline buttons for quantities 1-5.

### Other Commands

```
/status                           # Show current orders
/ende                             # Close order early (creator only)
/stornieren                       # Cancel your order
/default                          # Show or configure group defaults
/gyroskop (as reply)              # Reopen or modify existing order
```

### Reply-Based Actions

- `/ende` as reply to gyroskop message: Close that specific order
- `/gyroskop [args]` as reply: Reopen closed order or change options

## Installation

### Prerequisites

1. **Telegram Bot Token**: Create a bot via [@BotFather](https://t.me/botfather) on Telegram
2. **PostgreSQL Database**: Version 12 or higher

### Docker

```bash
docker pull ghcr.io/tionis/gyroskop:latest

docker run -d \
  --name gyroskop-bot \
  -e TELEGRAM_BOT_TOKEN=your_token \
  -e POSTGRES_HOST=your_postgres_host \
  -e POSTGRES_PORT=5432 \
  -e POSTGRES_DB=gyroskop \
  -e POSTGRES_USER=gyroskop \
  -e POSTGRES_PASSWORD=your_password \
  -e POSTGRES_SSLMODE=require \
  ghcr.io/tionis/gyroskop:latest
```

### Docker Compose

```bash
# Copy example environment file
cp .env.example .env

# Edit .env with your configuration
# - Get bot token from @BotFather
# - Configure PostgreSQL settings

# Start bot and database
docker-compose up -d
```

### From Source

```bash
git clone https://github.com/tionis/gyroskop.git
cd gyroskop

# Set environment variables
export TELEGRAM_BOT_TOKEN=your_token
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export POSTGRES_DB=gyroskop
export POSTGRES_USER=gyroskop
export POSTGRES_PASSWORD=your_password
export POSTGRES_SSLMODE=disable

# Build and run
go build -o gyroskop-bot ./main.go
./gyroskop-bot
```

## Configuration

Environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `TELEGRAM_BOT_TOKEN` | Yes | - | Telegram bot token |
| `POSTGRES_HOST` | No | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | No | `5432` | PostgreSQL port |
| `POSTGRES_DB` | No | `gyroskop` | Database name |
| `POSTGRES_USER` | No | `gyroskop` | Database user |
| `POSTGRES_PASSWORD` | No | `gyroskop` | Database password |
| `POSTGRES_SSLMODE` | No | `disable` | SSL mode (disable/require/verify-ca/verify-full) |
| `METRICS_PORT` | No | `9090` | Port for Prometheus metrics endpoint |

## Prometheus Metrics

The bot exposes Prometheus metrics on `/metrics` endpoint (default port: 9090).

📊 **For detailed metrics documentation, see [METRICS.md](METRICS.md)**  
🚀 **For quick setup guide, see [QUICKSTART_METRICS.md](QUICKSTART_METRICS.md)**

### Available Metrics

**Gyroskop Metrics:**
- `gyroskop_created_total` - Total number of gyroskops created
- `gyroskop_closed_total` - Total number of gyroskops closed
- `gyroskop_auto_closed_expired_total` - Total number of gyroskops automatically closed due to expiration
- `gyroskop_reopened_total` - Total number of gyroskops reopened
- `gyroskop_active_count` - Current number of active gyroskops (gauge)
- `gyroskop_duration_minutes` - Duration of gyroskops in minutes (histogram)
- `gyroskop_orders_per_session` - Number of orders per gyroskop session (histogram)
- `gyroskop_items_per_session` - Number of items ordered per gyroskop session (histogram)
- `gyroskop_unique_users_per_session` - Number of unique users per gyroskop session (histogram)

**Order Metrics:**
- `gyroskop_orders_placed_total` - Total number of orders placed
- `gyroskop_orders_canceled_total` - Total number of orders canceled
- `gyroskop_order_items_total` - Total number of items ordered across all orders
- `gyroskop_food_option_orders_total{option}` - Total number of orders by food option

**Bot Activity Metrics:**
- `gyroskop_commands_received_total{command}` - Total number of commands received by type
- `gyroskop_messages_received_total` - Total number of messages received
- `gyroskop_callbacks_received_total` - Total number of callback queries received
- `gyroskop_button_clicks_total{action}` - Total number of button clicks (order/cancel)

**Error Metrics:**
- `gyroskop_errors_total{type}` - Total number of errors by type

**Chat Metrics:**
- `gyroskop_unique_chats_total` - Total number of unique chats/groups using the bot (gauge)

### Accessing Metrics

```bash
# View metrics locally
curl http://localhost:9090/metrics

# Configure Prometheus to scrape metrics
# Add to prometheus.yml:
scrape_configs:
  - job_name: 'gyroskop-bot'
    static_configs:
      - targets: ['localhost:9090']
```

### Docker Configuration

When running with Docker, expose the metrics port:

```bash
docker run -d \
  --name gyroskop-bot \
  -p 9090:9090 \
  -e TELEGRAM_BOT_TOKEN=your_token \
  -e METRICS_PORT=9090 \
  ...
  ghcr.io/tionis/gyroskop:latest
```

In `docker-compose.yml`:
```yaml
services:
  bot:
    ports:
      - "9090:9090"
    environment:
      METRICS_PORT: 9090
```

### Complete Monitoring Stack

A complete monitoring setup with Prometheus and Grafana is available:

```bash
# Copy the monitoring compose file
cp docker-compose.monitoring.yml docker-compose.yml

# Copy and edit the Prometheus configuration
cp prometheus.example.yml prometheus.yml

# Start the complete stack
docker-compose up -d

# Access services:
# - Bot metrics: http://localhost:9090/metrics
# - Prometheus UI: http://localhost:9091
# - Grafana: http://localhost:3000 (admin/admin)
```

In Grafana:
1. Add Prometheus data source: `http://prometheus:9090`
2. Create dashboards to visualize bot metrics
3. Set up alerts for error rates or inactive bots

Example Grafana queries:
- Total orders: `rate(gyroskop_orders_placed_total[5m])`
- Active gyroskops: `gyroskop_active_count`
- Average order size: `rate(gyroskop_order_items_total[5m]) / rate(gyroskop_orders_placed_total[5m])`
- Error rate: `rate(gyroskop_errors_total[5m])`

## Development

Requirements:
- Go 1.21+
- PostgreSQL 12+

### Database Setup

Option 1 - Using provided script:
```bash
sudo -u postgres psql -f setup.sql
```

Option 2 - Manual setup:
```bash
sudo -u postgres createdb gyroskop
sudo -u postgres createuser gyroskop
sudo -u postgres psql -c "ALTER USER gyroskop PASSWORD 'your_password';"
sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE gyroskop TO gyroskop;"
```

Tables are created automatically by the bot on first run.

### Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific package tests
go test ./internal/bot/... -v
```

### Local Development

```bash
# Set environment variables
export TELEGRAM_BOT_TOKEN=your_token
export POSTGRES_HOST=localhost
export POSTGRES_PORT=5432
export POSTGRES_DB=gyroskop
export POSTGRES_USER=gyroskop
export POSTGRES_PASSWORD=your_password
export POSTGRES_SSLMODE=disable

# Run the bot
go run main.go
```

## License

See LICENSE file.
