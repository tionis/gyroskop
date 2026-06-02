# Quick Start - Prometheus Metrics

## Access Metrics Endpoint

```bash
# Default endpoint (port 9090)
curl http://localhost:9090/metrics

# Custom port via environment variable
export METRICS_PORT=8080
curl http://localhost:8080/metrics
```

## Run with Docker

```bash
# Build and run
docker-compose up -d

# View metrics
curl http://localhost:9090/metrics

# View logs
docker-compose logs -f gyroskop
```

## Sample Metrics Output

```
# HELP gyroskop_active_count Current number of active gyroskops
# TYPE gyroskop_active_count gauge
gyroskop_active_count 3

# HELP gyroskop_created_total Total number of gyroskops created
# TYPE gyroskop_created_total counter
gyroskop_created_total 42

# HELP gyroskop_orders_placed_total Total number of orders placed
# TYPE gyroskop_orders_placed_total counter
gyroskop_orders_placed_total 128

# HELP gyroskop_order_items_total Total number of items ordered across all orders
# TYPE gyroskop_order_items_total counter
gyroskop_order_items_total 356

# HELP gyroskop_food_option_orders_total Total number of orders by food option
# TYPE gyroskop_food_option_orders_total counter
gyroskop_food_option_orders_total{option="Chicken"} 245
gyroskop_food_option_orders_total{option="Vegetarian"} 111

# HELP gyroskop_commands_received_total Total number of commands received by type
# TYPE gyroskop_commands_received_total counter
gyroskop_commands_received_total{command="gyroskop"} 42
gyroskop_commands_received_total{command="status"} 15
gyroskop_commands_received_total{command="ende"} 38
```

## Setup Prometheus

1. **Create prometheus.yml:**
```yaml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'gyroskop-bot'
    static_configs:
      - targets: ['localhost:9090']
```

2. **Run Prometheus:**
```bash
docker run -d \
  -p 9091:9090 \
  -v $(pwd)/prometheus.yml:/etc/prometheus/prometheus.yml \
  prom/prometheus
```

3. **Access Prometheus UI:**
   - URL: http://localhost:9091
   - Query examples:
     - `gyroskop_active_count`
     - `rate(gyroskop_orders_placed_total[5m])`
     - `sum by (option) (gyroskop_food_option_orders_total)`

## Setup Complete Monitoring Stack

```bash
# Use the provided monitoring compose file
docker-compose -f docker-compose.monitoring.yml up -d

# Services:
# - Bot: http://localhost:9090/metrics
# - Prometheus: http://localhost:9091
# - Grafana: http://localhost:3000 (admin/admin)
# - Dashboard: http://localhost:3000/d/gyroskop-overview
```

## Grafana Setup

The monitoring compose stack provisions Grafana automatically:

- Prometheus data source: `http://prometheus:9090`
- Dashboard: `Gyroskop / Gyroskop Overview`
- Dashboard JSON: `grafana/dashboards/gyroskop-overview.json`

You can still import the dashboard JSON manually in another Grafana instance.

## Common Issues

### Metrics endpoint not accessible
- Check if bot is running: `docker-compose ps`
- Check port mapping: `docker-compose logs gyroskop`
- Verify METRICS_PORT environment variable

### No data in Prometheus
- Verify scrape config targets
- Check Prometheus logs: `docker-compose logs prometheus`
- Ensure bot metrics endpoint is accessible from Prometheus container

### Grafana can't connect to Prometheus
- Use container name in data source URL: `http://prometheus:9090`
- Verify both containers are on same network
- Check Grafana logs: `docker-compose logs grafana`
