package kf

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"shared/constants"
	"shared/utils"

	"github.com/IBM/sarama"
)

type KafkaPublisher struct {
	producer sarama.SyncProducer
}

// Singleton fields
var (
	singletonPub *KafkaPublisher
	pubInitOnce  sync.Once
	pubInitErr   error
)

// InitKafkaPublisher initializes the singleton publisher
func InitKafkaPublisher() error {
	pubInitOnce.Do(func() {
		cfg := &Config{
			Brokers:  utils.SplitAndTrim(constants.KafkaBrokers),
			Username: constants.KafkaUser,
			Password: constants.KafkaPass,
			GroupID:  "", // not needed for publisher
		}

		saramaCfg := newSaramaConfig(cfg)

		producer, err := sarama.NewSyncProducer(cfg.Brokers, saramaCfg)
		if err != nil {
			pubInitErr = fmt.Errorf("failed to create Kafka producer: %w", err)
			return
		}

		singletonPub = &KafkaPublisher{
			producer: producer,
		}
	})

	return pubInitErr
}

// GetKafkaPublisher returns the singleton instance
func GetKafkaPublisher() (*KafkaPublisher, error) {
	if singletonPub == nil {
		return nil, fmt.Errorf("KafkaPublisher not initialized. Call InitKafkaPublisher() first")
	}
	return singletonPub, nil
}

// Publish sends a message to Kafka (with retry & DLQ fallback). No Redis.
func (kp *KafkaPublisher) Publish(topic string, key string, data any, retries int) error {
	value, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("❌ failed to marshal data: %w", err)
	}

	// Retry publishing to Kafka
	for attempt := 0; attempt <= retries; attempt++ {
		_, _, err = kp.producer.SendMessage(&sarama.ProducerMessage{
			Topic: topic,
			Key:   sarama.StringEncoder(key),
			Value: sarama.ByteEncoder(value),
		})

		if err == nil {
			return nil
		}

		log.Printf("⚠️ Kafka publish failed (attempt %d/%d): %v", attempt+1, retries+1, err)
	}

	// Publish to DLQ as fallback
	dlqTopic := fmt.Sprintf("dlq.%s", topic)

	_, _, dlqErr := kp.producer.SendMessage(&sarama.ProducerMessage{
		Topic: dlqTopic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	})

	if dlqErr != nil {
		return fmt.Errorf("❌ DLQ publish failed (%s): %v (original error: %v)", dlqTopic, dlqErr, err)
	}

	return fmt.Errorf("⚠️ max retries reached. Sent to DLQ topic %s: %w", dlqTopic, err)
}

// CloseKafkaPublisher safely closes the producer
func CloseKafkaPublisher() error {
	if singletonPub != nil && singletonPub.producer != nil {
		if err := singletonPub.producer.Close(); err != nil {
			return fmt.Errorf("error closing Kafka producer: %w", err)
		}
		singletonPub = nil
	}
	return nil
}

// PublishEvent publishes a structured event
func PublishEvent(ctx context.Context, eventType string, aggregateID string, payload map[string]interface{}) error {
	log.Printf("═══════════════════════════════════════════════════════════════")
	log.Printf("📤 [EVENT PUBLISH] Publishing event")

	// Validation
	if eventType == "" {
		return fmt.Errorf("event_type is required")
	}
	if aggregateID == "" {
		return fmt.Errorf("aggregate_id is required")
	}
	if payload == nil {
		return fmt.Errorf("payload is required")
	}

	payloadKeys := getPayloadKeys(payload)

	log.Printf("event_type=%s", eventType)
	log.Printf("aggregate_id=%s", aggregateID)
	log.Printf("payload_keys=%v", payloadKeys)

	kp, err := GetKafkaPublisher()
	if err != nil {
		log.Printf("❌ failed to get publisher: %v", err)
		return err
	}

	event := map[string]interface{}{
		"event_type":   eventType,
		"aggregate_id": aggregateID,
		"payload":      payload,
		"timestamp":    time.Now().Unix(),
	}

	// Topic is the event type
	if err := kp.Publish(eventType, aggregateID, event, 3); err != nil {
		log.Printf("❌ Kafka publish failed: %v", err)
		return err
	}

	log.Printf("✅ [EVENT PUBLISH] Success")
	log.Printf("═══════════════════════════════════════════════════════════════")
	return nil
}

// Extract payload keys for logging
func getPayloadKeys(payload map[string]interface{}) []string {
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	return keys
}
