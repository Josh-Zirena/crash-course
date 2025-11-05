package main

import (
	"errors"
	"fmt"
	// "log"
)

var (
	ErrNotImplemented = errors.New("not implemented")
	ErrTruckNotFound  = errors.New("truck not found")
)

type Truck interface {
	LoadCargo() error
	UnloadCargo() error
}

type NormalTruck struct {
	id    string
	cargo int
}

func (t *NormalTruck) LoadCargo() error {
	t.cargo += 1
	return nil
}

func (t *NormalTruck) UnloadCargo() error {
	t.cargo = 0
	return nil
}

type ElectricTruck struct {
	id      string
	cargo   int
	battery float64
}

func (e *ElectricTruck) LoadCargo() error {
	e.cargo += 1
	e.battery -= 1.0
	return nil
}

func (e *ElectricTruck) UnloadCargo() error {
	e.cargo = 0
	e.battery += -1
	return nil
}

func processTruck(truck Truck) error {
	fmt.Printf("Processing truck %+v\n", truck)

	err := truck.LoadCargo()
	if err != nil {
		return fmt.Errorf("Error loading cargo: %w", err)
	}

	err = truck.UnloadCargo()
	if err != nil {
		return fmt.Errorf("Error unloading cargo: %w", err)
	}

	// if we don't return an error, the truck is considered processed successfully
	return nil
}

// func main() {
// 	nt := &NormalTruck{id: "TRK001"}
// 	et := &ElectricTruck{id: "TRK002"}

// 	person := make(map[string]interface{}, 0)
// 	person["name"] = "John Doe"
// 	person["age"] = 31

// 	age, exists := person["width"].(int)
// 	if !exists {
// 		log.Fatalf("Age not found or not an integer")
// 		return
// 	}

// 	log.Println(age)

// 	err := processTruck(nt)
// 	if err != nil {
// 		log.Fatalf("Error processing truck: %s", err)
// 	}

// 	err = processTruck(et)
// 	if err != nil {
// 		log.Fatalf("Error processing truck: %s", err)
// 	}

// 	log.Println(nt.cargo)
// 	log.Println(et.battery)
// }
