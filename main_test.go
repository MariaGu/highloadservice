package main

import (
	"testing"
	"time"
)

func TestRollingAverage(t *testing.T) {
	service, err := NewService("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}

	values := []float64{120, 100, 105, 115, 120, 75, 100, 110, 110, 115}
	expectedAvg := 107.5

	for _, v := range values {
		service.processMetricValue(v)
	}

	service.analytics.mu.RLock()
	prediction := service.analytics.prediction
	service.analytics.mu.RUnlock()

	tolerance := 0.1
	if prediction < expectedAvg-tolerance || prediction > expectedAvg+tolerance {
		t.Errorf("Expected prediction ~%.2f, got %.2f", expectedAvg, prediction)
	}
}

func TestZScoreAnomalyDetection(t *testing.T) {
	service, err := NewService("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}

	for i := 0; i < windowSize; i++ {
		service.processMetricValue(100.0)
	}

	initialAnomalies := service.analytics.anomalyCount

	service.processMetricValue(300.0) 

	service.analytics.mu.RLock()
	anomalyCount := service.analytics.anomalyCount
	service.analytics.mu.RUnlock()

	if anomalyCount <= initialAnomalies {
		t.Error("Anomaly should have been detected")
	}
}

func TestMetricStructure(t *testing.T) {
	metric := Metric{
		Timestamp: time.Now(),
		CPU:       50.5,
		RPS:       100.0,
	}

	if metric.CPU != 50.5 {
		t.Errorf("Expected CPU 50.5, got %.2f", metric.CPU)
	}

	if metric.RPS != 100.0 {
		t.Errorf("Expected RPS 100.0, got %.2f", metric.RPS)
	}
}

