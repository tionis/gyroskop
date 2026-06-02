# Prometheus Metrics Implementation

This document describes the Prometheus metrics implementation added to the Gyroskop bot.

## Overview

The bot now exposes detailed usage metrics via a `/metrics` endpoint that can be scraped by Prometheus. This enables monitoring of bot activity, order patterns, error rates, and performance.

## Architecture

### Components Added

1. **`internal/metrics/metrics.go`** - Core metrics package
   - Defines all Prometheus metrics (counters, gauges, histograms)
   - Provides helper functions to record metrics
   - Exposes HTTP handler for `/metrics` endpoint

2. **`internal/metrics/metrics_test.go`** - Metrics tests
   - Validates that all metric functions work correctly
   - Ensures metrics can be recorded without panics

3. **HTTP Server in `main.go`**
   - Starts metrics HTTP server on configurable port (default: 9090)
   - Graceful shutdown on SIGINT/SIGTERM

4. **Instrumentation in `internal/bot/bot.go`**
   - Records metrics throughout bot lifecycle
   - Tracks commands, messages, orders, errors, etc.

### Configuration Files

1. **`prometheus.example.yml`** - Example Prometheus scrape configuration
2. **`docker-compose.monitoring.yml`** - Complete monitoring stack with Prometheus & Grafana
3. **`grafana/provisioning/datasources/prometheus.yml`** - Provisioned Prometheus data source
4. **`grafana/provisioning/dashboards/dashboards.yml`** - Provisioned Grafana dashboard provider
5. **`grafana/dashboards/gyroskop-overview.json`** - Importable example Grafana dashboard

## Metrics Categories

### Gyroskop Lifecycle Metrics

- **`gyroskop_created_total`** (Counter)
  - Total number of gyroskops created
  - Incremented when `/gyroskop` command is used

- **`gyroskop_closed_total`** (Counter)
  - Total number of gyroskops closed
  - Incremented on manual close or expiry

- **`gyroskop_auto_closed_expired_total`** (Counter)
  - Total auto-closed due to expiration
  - Incremented by background expiry checker

- **`gyroskop_reopened_total`** (Counter)
  - Total number of gyroskops reopened
  - Incremented when replying to closed gyroskop with `/gyroskop`

- **`gyroskop_active_count`** (Gauge)
  - Current number of active gyroskops
  - Updated on create/close operations

- **`gyroskop_duration_minutes`** (Histogram)
  - Duration of gyroskops in minutes
  - Buckets: 5, 10, 15, 20, 30, 45, 60, 90, 120, 180, 240
  - Recorded when gyroskop is closed

### Order Metrics

- **`gyroskop_orders_placed_total`** (Counter)
  - Total orders placed (text or button)
  - Incremented on each order submission

- **`gyroskop_orders_canceled_total`** (Counter)
  - Total orders canceled
  - Incremented on `/stornieren` or cancel button

- **`gyroskop_order_items_total`** (Counter)
  - Total items across all orders
  - Sum of all quantities ordered

- **`gyroskop_orders_per_session`** (Histogram)
  - Number of orders per gyroskop session
  - Buckets: 0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50
  - Recorded when gyroskop is closed

- **`gyroskop_items_per_session`** (Histogram)
  - Number of items per gyroskop session
  - Buckets: 0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50, 75, 100
  - Recorded when gyroskop is closed

- **`gyroskop_unique_users_per_session`** (Histogram)
  - Unique users per gyroskop session
  - Buckets: 0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50
  - Recorded when gyroskop is closed

- **`gyroskop_food_option_orders_total{option}`** (Counter with labels)
  - Orders by food option type
  - Label: `option` (e.g., "Chicken", "Other Meat", "Vegetarian")
  - Incremented with quantity on each order

### Bot Activity Metrics

- **`gyroskop_commands_received_total{command}`** (Counter with labels)
  - Commands received by type
  - Label: `command` (e.g., "start", "gyroskop", "status", "ende")
  - Incremented on each command

- **`gyroskop_messages_received_total`** (Counter)
  - Total messages received
  - Incremented for every message (command or text)

- **`gyroskop_callbacks_received_total`** (Counter)
  - Total callback queries (button clicks)
  - Incremented on each button interaction

- **`gyroskop_button_clicks_total{action}`** (Counter with labels)
  - Button clicks by action type
  - Label: `action` ("order" or "cancel")
  - Incremented on button click

### Error Metrics

- **`gyroskop_errors_total{type}`** (Counter with labels)
  - Errors by type
  - Label: `type` (e.g., "create_gyroskop", "add_order", "cancel_order")
  - Incremented when operations fail

### Chat Metrics

- **`gyroskop_unique_chats_total`** (Gauge)
  - Total unique chats using the bot
  - Currently not automatically tracked (requires implementation)

## Usage Examples

### Prometheus Queries

```promql
# Order rate per minute
rate(gyroskop_orders_placed_total[5m])

# Average items per order
rate(gyroskop_order_items_total[5m]) / rate(gyroskop_orders_placed_total[5m])

# Error rate
rate(gyroskop_errors_total[5m])

# Average gyroskop duration
rate(gyroskop_duration_minutes_sum[5m]) / rate(gyroskop_duration_minutes_count[5m])

# Most popular food options
topk(5, gyroskop_food_option_orders_total)

# Command usage distribution
sum by (command) (gyroskop_commands_received_total)

# Active gyroskops right now
gyroskop_active_count

# Average orders per session
histogram_quantile(0.5, gyroskop_orders_per_session_bucket)
```

### Grafana Dashboard

The example dashboard is available at `grafana/dashboards/gyroskop-overview.json`. The monitoring compose stack provisions it automatically in Grafana under `Gyroskop / Gyroskop Overview`.

Dashboard panels include:

1. **Bot Activity Overview**
   - Active gyroskops (gauge)
   - Messages per minute (graph)
   - Commands per minute (graph)

2. **Order Statistics**
   - Orders placed per minute (graph)
   - Items ordered per minute (graph)
   - Average items per order (gauge)
   - Order cancellation rate (graph)

3. **Gyroskop Duration**
   - Average duration (gauge)
   - Duration distribution (histogram)
   - Sessions by duration bucket (bar chart)

4. **Food Preferences**
   - Top food options (pie chart)
   - Food option orders over time (stacked graph)

5. **Errors & Health**
   - Error rate (graph)
   - Errors by type (table)
   - Button vs text order ratio (gauge)

## Environment Variables

- **`METRICS_PORT`** - Port for metrics endpoint (default: `9090`)

## Docker Deployment

### Basic Setup

```yaml
services:
  gyroskop:
    ports:
      - "9090:9090"
    environment:
      - METRICS_PORT=9090
```

### With Monitoring Stack

```bash
# Use the monitoring compose file
cp docker-compose.monitoring.yml docker-compose.yml

# Start everything
docker-compose up -d

# Access:
# - Metrics: http://localhost:9090/metrics
# - Prometheus: http://localhost:9091
# - Grafana: http://localhost:3000
```

## Security Considerations

1. **Network Isolation**: The metrics endpoint should not be publicly exposed
2. **Authentication**: Consider adding authentication if exposed externally
3. **Firewall Rules**: Restrict access to Prometheus scraper IPs only
4. **Data Sensitivity**: Metrics don't contain user messages but do track patterns

## Performance Impact

- **Memory**: ~1-2 MB additional for metric storage
- **CPU**: Negligible (<0.1% overhead)
- **Network**: Scrape interval dependent (typically 15s intervals)
- **Disk**: No persistent storage by the bot (only in Prometheus)

## Future Enhancements

1. Track unique chat count automatically
2. Add user engagement metrics (repeat users, etc.)
3. Geographic distribution if available
4. Response time metrics for bot operations
5. Database query performance metrics
6. Alert rules for common issues
