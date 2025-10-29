package metrics

import (
	"testing"
)

func TestMetricsInitialization(t *testing.T) {
	// Test that metrics are initialized and can be called without panic
	t.Run("RecordGyroskopCreated", func(t *testing.T) {
		RecordGyroskopCreated()
	})

	t.Run("RecordGyroskopClosed", func(t *testing.T) {
		RecordGyroskopClosed(30.0, 5, 15, 5)
	})

	t.Run("RecordGyroskopAutoClosedExpired", func(t *testing.T) {
		RecordGyroskopAutoClosedExpired()
	})

	t.Run("RecordGyroskopReopened", func(t *testing.T) {
		RecordGyroskopReopened()
	})

	t.Run("RecordOrderPlaced", func(t *testing.T) {
		RecordOrderPlaced()
	})

	t.Run("RecordOrderCanceled", func(t *testing.T) {
		RecordOrderCanceled()
	})

	t.Run("RecordOrderItems", func(t *testing.T) {
		RecordOrderItems(5)
	})

	t.Run("RecordCommand", func(t *testing.T) {
		RecordCommand("start")
		RecordCommand("gyroskop")
	})

	t.Run("RecordMessage", func(t *testing.T) {
		RecordMessage()
	})

	t.Run("RecordCallback", func(t *testing.T) {
		RecordCallback()
	})

	t.Run("RecordButtonClick", func(t *testing.T) {
		RecordButtonClick("order")
		RecordButtonClick("cancel")
	})

	t.Run("RecordFoodOptionOrder", func(t *testing.T) {
		RecordFoodOptionOrder("Fleisch", 2)
		RecordFoodOptionOrder("Vegetarisch", 3)
	})

	t.Run("RecordError", func(t *testing.T) {
		RecordError("test_error")
	})

	t.Run("SetActiveGyroskops", func(t *testing.T) {
		SetActiveGyroskops(5)
		SetActiveGyroskops(0)
	})

	t.Run("SetUniqueChats", func(t *testing.T) {
		SetUniqueChats(10)
		SetUniqueChats(0)
	})
}

func TestMetricsHandler(t *testing.T) {
	// Test that the handler can be created without panic
	handler := Handler()
	if handler == nil {
		t.Error("Handler() returned nil")
	}
}
