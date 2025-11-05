package main

import (
	"log"
	"testing"
)

func TestMain(t *testing.T) {
	t.Run("processTruck", func(t *testing.T) {
		t.Run("should load and unload a truck cargo", func(t *testing.T) {
			nt := &NormalTruck{id: "TRK001"}
			et := &ElectricTruck{id: "TRK002"}

			err := processTruck(nt)
			if err != nil {
				log.Fatalf("Error processing truck: %s", err)
			}

			err = processTruck(et)
			if err != nil {
				log.Fatalf("Error processing truck: %s", err)
			}
		})
	})
}
