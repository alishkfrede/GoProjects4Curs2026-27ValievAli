package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/IBM/sarama" 
)

var (
	lastMetric map[string]interface{}
	mu         sync.Mutex
)

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	
	if lastMetric == nil {
		w.Write([]byte(`{"status": "waiting for data..."}`))
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lastMetric)
}

func main() {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumer, err := sarama.NewConsumer([]string{"kafka:9092"}, config)
	if err != nil {
		log.Fatalf("Failed to start consumer: %s", err)
	}
	defer consumer.Close()

	topic := "system-metrics"
	partitionList, err := consumer.Partitions(topic)
	if err != nil {
		log.Fatalf("Failed to get partitions: %s", err)
	}

	fmt.Println("Consumer started. Listening for metrics...")

	for _, partition := range partitionList {
		pc, err := consumer.ConsumePartition(topic, partition, sarama.OffsetNewest)
		if err != nil {
			log.Fatalf("Failed to consume partition: %s", err)
		}

		go func(pc sarama.PartitionConsumer) {
			defer pc.Close()
			for message := range pc.Messages() {
				var metric map[string]interface{}
				json.Unmarshal(message.Value, &metric)

				mu.Lock()
				lastMetric = metric
				mu.Unlock()

				fmt.Printf("Received: %+v\n", metric)
			}
		}(pc)
	}

	fmt.Println("Web server starting on :8080 ...")
	http.HandleFunc("/metrics", metricsHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}