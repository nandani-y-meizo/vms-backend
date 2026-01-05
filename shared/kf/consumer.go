package kf

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

// HandlerFunc defines the signature for message handlers
type HandlerFunc func(message *sarama.ConsumerMessage) error

// ConsumerManager manages the Kafka consumer lifecycle
type ConsumerManager struct {
	config        *Config
	consumerGroup sarama.ConsumerGroup
	handler       HandlerFunc
	ctx           context.Context
	cancel        context.CancelFunc
}

// NewConsumerManager creates a new consumer manager
func NewConsumerManager(cfg *Config, handler HandlerFunc) (*ConsumerManager, error) {
	saramaConfig := newSaramaConfig(cfg)

	consumerGroup, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.GroupID, saramaConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &ConsumerManager{
		config:        cfg,
		consumerGroup: consumerGroup,
		handler:       handler,
		ctx:           ctx,
		cancel:        cancel,
	}, nil
}

// Start begins consuming messages
func (cm *ConsumerManager) Start() error {
	if len(cm.config.Topics) == 0 {
		return fmt.Errorf("no topics provided in configuration")
	}

	handler := &ConsumerGroupHandler{handler: cm.handler}

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("❌ Panic in consumer goroutine: %v", r)
			}
		}()

		for {
			select {
			case <-cm.ctx.Done():
				log.Println("🛑 Consumer context cancelled, stopping consumer loop...")
				return

			default:
				err := cm.consumerGroup.Consume(cm.ctx, cm.config.Topics, handler)
				if err != nil {
					log.Printf("❌ Kafka consume error: %v", err)
					time.Sleep(2 * time.Second) // avoid tight failure loop
				}
			}
		}
	}()

	log.Printf("🚀 Kafka Consumer started:")
	log.Printf("   • Topics: %v", cm.config.Topics)
	log.Printf("   • GroupID: %s", cm.config.GroupID)
	log.Printf("   • Brokers: %v", cm.config.Brokers)
	log.Printf("   • Offset: OLDest (dev mode)")
	return nil
}

// Stop gracefully shuts down the consumer
func (cm *ConsumerManager) Stop() error {
	log.Println("🛑 Stopping Kafka consumer...")

	cm.cancel()

	if err := cm.consumerGroup.Close(); err != nil {
		return fmt.Errorf("failed to close consumer group: %w", err)
	}

	log.Println("✅ Kafka consumer stopped")
	return nil
}

// ConsumerGroupHandler implements sarama.ConsumerGroupHandler
type ConsumerGroupHandler struct {
	handler HandlerFunc
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	log.Println("📘 Consumer group session setup")
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	log.Println("📕 Consumer group session cleanup")
	return nil
}

// ConsumeClaim runs the consumption loop
func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	log.Printf("📥 Consuming partition=%d, initial_offset=%d", claim.Partition(), claim.InitialOffset())

	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				continue
			}

			log.Printf(
				"📨 Message received: topic=%s partition=%d offset=%d key=%s size=%d",
				message.Topic, message.Partition, message.Offset, string(message.Key), len(message.Value),
			)

			if err := h.handler(message); err != nil {
				log.Printf("❌ Handler error: topic=%s partition=%d offset=%d err=%v",
					message.Topic, message.Partition, message.Offset, err)
			} else {
				log.Printf("✅ Message processed: topic=%s partition=%d offset=%d",
					message.Topic, message.Partition, message.Offset)
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			log.Printf("🛑 Partition claim context done: %d", claim.Partition())
			return nil
		}
	}
}

// newSaramaConfig creates a new Sarama configuration
// newSaramaConfig creates a new Sarama configuration
func newSaramaConfig(cfg *Config) *sarama.Config {
	config := sarama.NewConfig()

	config.Producer.Return.Successes = true

	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Version = sarama.V2_8_0_0

	// SASL Setup (Redpanda SASL_PLAINTEXT)
	config.Net.SASL.Enable = true
	config.Net.SASL.Handshake = true
	config.Net.SASL.Version = sarama.SASLHandshakeV1
	config.Net.SASL.Mechanism = sarama.SASLTypePlaintext

	config.Net.SASL.User = cfg.Username
	config.Net.SASL.Password = cfg.Password

	// No TLS
	config.Net.TLS.Enable = false

	return config
}
