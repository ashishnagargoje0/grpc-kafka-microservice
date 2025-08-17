package kafka

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"github.com/IBM/sarama"
	"github.com/ashishnagargoje0/grpc-kafka-microservice/internal/models"
)


type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	topics        []string
	handlers      map[string]func(models.UserEvent) error
	mu            sync.RWMutex
}

type ConsumerGroupHandler struct {
	consumer *Consumer
}

func NewConsumer(brokers []string, groupID string, topics []string) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetOldest

	consumerGroup, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	return &Consumer{
		consumerGroup: consumerGroup,
		topics:        topics,
		handlers:      make(map[string]func(models.UserEvent) error),
	}, nil
}

func (c *Consumer) RegisterHandler(eventType string, handler func(models.UserEvent) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[eventType] = handler
}

func (c *Consumer) Start(ctx context.Context) error {
	handler := &ConsumerGroupHandler{consumer: c}
	
	for {
		if err := c.consumerGroup.Consume(ctx, c.topics, handler); err != nil {
			log.Printf("Error from consumer: %v", err)
			return err
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (c *Consumer) Close() error {
	return c.consumerGroup.Close()
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			var event models.UserEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				session.MarkMessage(message, "")
				continue
			}

			h.consumer.mu.RLock()
			handler, exists := h.consumer.handlers[event.Type]
			h.consumer.mu.RUnlock()

			if exists {
				if err := handler(event); err != nil {
					log.Printf("Error handling event: %v", err)
					// You might want to implement retry logic here
				} else {
					log.Printf("Successfully processed event: %s for user: %s", event.Type, event.User.ID)
				}
			} else {
				log.Printf("No handler registered for event type: %s", event.Type)
			}

			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}