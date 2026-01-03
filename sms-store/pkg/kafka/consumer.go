package kafka

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/IBM/sarama"
	"github.com/sms-store/internal/model"
	"github.com/sms-store/internal/service"
)

type Consumer struct {
	brokers    []string
	topic      string
	groupID    string
	smsService *service.SmsService
	consumer   sarama.ConsumerGroup
	ready      chan bool
}

func NewConsumer(brokers []string, topic, groupID string, smsService *service.SmsService) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Version = sarama.V2_6_0_0
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumer, err := sarama.NewConsumerGroup(brokers, groupID, config)
	if err != nil {
		return nil, err
	}

	return &Consumer{
		brokers:    brokers,
		topic:      topic,
		groupID:    groupID,
		smsService: smsService,
		consumer:   consumer,
		ready:      make(chan bool),
	}, nil
}

func (c *Consumer) Start() {
	sigterm := make(chan os.Signal, 1)
	signal.Notify(sigterm, os.Interrupt, syscall.SIGTERM)

	handler := &ConsumerGroupHandler{
		smsService: c.smsService,
		ready:      c.ready,
	}

	go func() {
		for {
			err := c.consumer.Consume(
				context.Background(),
				[]string{c.topic},
				handler,
			)
			if err != nil {
				log.Printf("Error from Kafka consumer: %v", err)
			}
		}
	}()

	<-c.ready
	log.Println("Kafka consumer started successfully")

	<-sigterm
	log.Println("Shutting down Kafka consumer...")
	if err := c.consumer.Close(); err != nil {
		log.Printf("Error closing consumer: %v", err)
	}
}

type ConsumerGroupHandler struct {
	smsService *service.SmsService
	ready      chan bool
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	close(h.ready)
	log.Println("Consumer group handler setup")
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	log.Println("Consumer group handler cleanup")
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {

	for message := range claim.Messages() {
		log.Printf(
			"Received message from Kafka: partition=%d offset=%d",
			message.Partition,
			message.Offset,
		)

		var event model.SmsEvent
		if err := json.Unmarshal(message.Value, &event); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			session.MarkMessage(message, "")
			continue
		}

		if err := h.smsService.StoreSmsEvent(&event); err != nil {
			log.Printf("Error storing SMS event: %v", err)
			continue
		}

		session.MarkMessage(message, "")
		log.Printf("Successfully processed message: messageId=%s", event.MessageID)
	}

	return nil
}
