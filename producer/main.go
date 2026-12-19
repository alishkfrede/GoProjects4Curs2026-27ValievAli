package main

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama" 
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

type Metric struct {
	Timestamp      string  `json:"timestamp"`
	CPUPercent     float64 `json:"cpu_percent"`
	MemUsedPercent float64 `json:"mem_used_percent"`
}

func main() {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	
	producer, err := sarama.NewSyncProducer([]string{"kafka:9092"}, config)
	if err != nil {
		log.Fatalf("Failed to start Kafka producer: %s", err)
	}
	defer producer.Close()

	fmt.Println("Producer started. Collecting metrics...")
	topic := "system-metrics"

	for {
		cpuPercent, _ := cpu.Percent(time.Second, false)
		memStat, _ := mem.VirtualMemory()

		metric := Metric{
			Timestamp:      time.Now().Format(time.RFC3339),
			CPUPercent:     cpuPercent[0],
			MemUsedPercent: memStat.UsedPercent,
		}

		msgBytes, _ := json.Marshal(metric)

		msg := &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.StringEncoder(msgBytes),
		}

		partition, offset, err := producer.SendMessage(msg)
		if err != nil {
			log.Printf("FAILED to send message: %s\n", err)
		} else {
			fmt.Printf("Sent metric: CPU=%.2f%%, Mem=%.2f%% (Partition: %d, Offset: %d)\n", 
				metric.CPUPercent, metric.MemUsedPercent, partition, offset)
		}

		time.Sleep(2 * time.Second)
	}
}