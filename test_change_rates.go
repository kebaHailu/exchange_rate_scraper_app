package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Test script to demonstrate change rate functionality

func main() {
	baseURL := "http://localhost:8080/api/v1"
	
	fmt.Println("🔄 Testing Change Rate Functionality")
	fmt.Println("====================================")
	
	// Test 1: First call (should have no changes)
	fmt.Println("\n1. First API call (should have no changes)...")
	resp, err := http.Get(baseURL + "/exchange_rate")
	if err != nil {
		fmt.Printf("❌ First call failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("✅ First call response (status: %d): %s\n", resp.StatusCode, string(body))
	
	// Wait a bit to simulate time passing
	fmt.Println("\n⏳ Waiting 5 seconds to simulate time passing...")
	time.Sleep(5 * time.Second)
	
	// Test 2: Second call (should show changes if CBE updated)
	fmt.Println("\n2. Second API call (should show changes if available)...")
	resp2, err := http.Get(baseURL + "/exchange_rate")
	if err != nil {
		fmt.Printf("❌ Second call failed: %v\n", err)
		return
	}
	defer resp2.Body.Close()
	
	body2, _ := io.ReadAll(resp2.Body)
	fmt.Printf("✅ Second call response (status: %d): %s\n", resp2.StatusCode, string(body2))
	
	// Test 3: Get stored data to see change rates
	fmt.Println("\n3. Getting stored data to see change rates...")
	resp3, err := http.Get(baseURL + "/data")
	if err != nil {
		fmt.Printf("❌ Get data failed: %v\n", err)
		return
	}
	defer resp3.Body.Close()
	
	body3, _ := io.ReadAll(resp3.Body)
	fmt.Printf("✅ Stored data response: %s\n", string(body3))
	
	fmt.Println("\n🎉 Change rate testing completed!")
	fmt.Println("\n📊 Expected Results:")
	fmt.Println("- First call: All change rates should be 0")
	fmt.Println("- Second call: May show changes if CBE updated data")
	fmt.Println("- Change rates are calculated as: current_rate - previous_rate")
} 