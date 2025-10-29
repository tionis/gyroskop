package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Gyroskop-related metrics
	GyroskopsCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_created_total",
		Help: "Total number of gyroskops created",
	})

	GyroskopsClosed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_closed_total",
		Help: "Total number of gyroskops closed",
	})

	GyroskopsAutoCloseExpired = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_auto_closed_expired_total",
		Help: "Total number of gyroskops automatically closed due to expiration",
	})

	GyroskopsReopened = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_reopened_total",
		Help: "Total number of gyroskops reopened",
	})

	GyroskopsActive = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gyroskop_active_count",
		Help: "Current number of active gyroskops",
	})

	GyroskopDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "gyroskop_duration_minutes",
		Help:    "Duration of gyroskops in minutes",
		Buckets: []float64{5, 10, 15, 20, 30, 45, 60, 90, 120, 180, 240},
	})

	// Order-related metrics
	OrdersPlaced = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_orders_placed_total",
		Help: "Total number of orders placed",
	})

	OrdersCanceled = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_orders_canceled_total",
		Help: "Total number of orders canceled",
	})

	OrderItemsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_order_items_total",
		Help: "Total number of items ordered across all orders",
	})

	OrdersPerGyroskop = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "gyroskop_orders_per_session",
		Help:    "Number of orders per gyroskop session",
		Buckets: []float64{0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50},
	})

	ItemsPerGyroskop = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "gyroskop_items_per_session",
		Help:    "Number of items ordered per gyroskop session",
		Buckets: []float64{0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50, 75, 100},
	})

	// Command-related metrics
	CommandsReceived = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gyroskop_commands_received_total",
		Help: "Total number of commands received by type",
	}, []string{"command"})

	MessagesReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_messages_received_total",
		Help: "Total number of messages received",
	})

	CallbacksReceived = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gyroskop_callbacks_received_total",
		Help: "Total number of callback queries received",
	})

	// Button usage metrics
	ButtonClicks = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gyroskop_button_clicks_total",
		Help: "Total number of button clicks",
	}, []string{"action"}) // action can be "order", "cancel"

	// Food option metrics
	FoodOptionOrders = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gyroskop_food_option_orders_total",
		Help: "Total number of orders by food option",
	}, []string{"option"})

	// Error metrics
	ErrorsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gyroskop_errors_total",
		Help: "Total number of errors by type",
	}, []string{"type"})

	// User activity metrics
	UniqueUsersPerGyroskop = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "gyroskop_unique_users_per_session",
		Help:    "Number of unique users per gyroskop session",
		Buckets: []float64{0, 1, 2, 3, 5, 7, 10, 15, 20, 30, 50},
	})

	// Group/Chat metrics
	UniqueChats = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "gyroskop_unique_chats_total",
		Help: "Total number of unique chats/groups using the bot",
	})
)

// Handler returns the Prometheus HTTP handler for the /metrics endpoint
func Handler() http.Handler {
	return promhttp.Handler()
}

// RecordGyroskopCreated increments the gyroskops created counter
func RecordGyroskopCreated() {
	GyroskopsCreated.Inc()
}

// RecordGyroskopClosed records a gyroskop closure with its statistics
func RecordGyroskopClosed(durationMinutes float64, numOrders, numItems, numUsers int) {
	GyroskopsClosed.Inc()
	GyroskopDuration.Observe(durationMinutes)
	OrdersPerGyroskop.Observe(float64(numOrders))
	ItemsPerGyroskop.Observe(float64(numItems))
	UniqueUsersPerGyroskop.Observe(float64(numUsers))
}

// RecordGyroskopAutoClosedExpired increments the auto-closed expired counter
func RecordGyroskopAutoClosedExpired() {
	GyroskopsAutoCloseExpired.Inc()
}

// RecordGyroskopReopened increments the reopened counter
func RecordGyroskopReopened() {
	GyroskopsReopened.Inc()
}

// RecordOrderPlaced increments the orders placed counter
func RecordOrderPlaced() {
	OrdersPlaced.Inc()
}

// RecordOrderCanceled increments the orders canceled counter
func RecordOrderCanceled() {
	OrdersCanceled.Inc()
}

// RecordOrderItems records the number of items in an order
func RecordOrderItems(count int) {
	OrderItemsTotal.Add(float64(count))
}

// RecordCommand increments the command counter for a specific command
func RecordCommand(command string) {
	CommandsReceived.WithLabelValues(command).Inc()
}

// RecordMessage increments the messages received counter
func RecordMessage() {
	MessagesReceived.Inc()
}

// RecordCallback increments the callbacks received counter
func RecordCallback() {
	CallbacksReceived.Inc()
}

// RecordButtonClick records a button click
func RecordButtonClick(action string) {
	ButtonClicks.WithLabelValues(action).Inc()
}

// RecordFoodOptionOrder records an order for a specific food option
func RecordFoodOptionOrder(option string, quantity int) {
	FoodOptionOrders.WithLabelValues(option).Add(float64(quantity))
}

// RecordError increments the error counter for a specific error type
func RecordError(errorType string) {
	ErrorsTotal.WithLabelValues(errorType).Inc()
}

// SetActiveGyroskops sets the current number of active gyroskops
func SetActiveGyroskops(count int) {
	GyroskopsActive.Set(float64(count))
}

// SetUniqueChats sets the total number of unique chats
func SetUniqueChats(count int) {
	UniqueChats.Set(float64(count))
}
