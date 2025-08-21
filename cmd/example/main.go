package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/bjacobt/tollspot-go-client/pkg/tollspot"
)

func GenerateRandomVIN() string {
	// Valid characters for VIN (excludes I, O, Q)
	vinChars := "ABCDEFGHJKLMNPRSTUVWXYZ0123456789"

	// Seed the random number generator
	rand.Seed(time.Now().UnixNano())

	vin := make([]byte, 17)
	for i := 0; i < 17; i++ {
		vin[i] = vinChars[rand.Intn(len(vinChars))]
	}

	return string(vin)
}

func main() {
	// Get API key from environment variable
	apiKey := os.Getenv("TOLLSPOT_API_KEY")
	if apiKey == "" {
		log.Fatal("TOLLSPOT_API_KEY environment variable is required")
	}

	baseUrl := os.Getenv("TOLLSPOT_BASE_URL")
	if apiKey == "" {
		log.Fatal("TOLLSPOT_BASE_URL environment variable is required")
	}

	// Initialize the client
	client := tollspot.NewClient(apiKey,
		tollspot.WithAPIVersion("1.2.0"),
		tollspot.WithBaseURL(baseUrl),
	)

	ctx := context.Background()

	fmt.Println("=== TollSpot API Client Example ===")

	// Example 1: List existing vehicles
	fmt.Println("1. Listing existing vehicles...")
	vehicles, err := client.GetVehicles(ctx, 0, 10)
	if err != nil {
		log.Printf("Failed to get vehicles: %v", err)
	} else {
		fmt.Printf("Found %d vehicles (showing first %d):\n", vehicles.Total, len(vehicles.Data))
		for _, v := range vehicles.Data {
			fmt.Printf("  - ID: %d, %s %s %s (%s) - Status: %s\n",
				v.ID,
				getIntValue(v.Year),
				v.VehicleMake,
				v.VehicleModel,
				v.LicensePlate,
				v.Status)
		}
	}

	// Example 2: Register a new vehicle (commented out to avoid creating test data)
	fmt.Println("\n2. Vehicle registration example (commented out)...")
	fmt.Println("   To test vehicle registration, uncomment the code below and modify the details")

	// vin := "1HGBH41JXMN" // First 11 characters for privacy
	vin := GenerateRandomVIN()
	year := 2023
	vehicleType := tollspot.VehicleTypeSedan
	hostID := "host_example_123"
	// partnerVehicleID := "partner_veh_example_123"

	partnerVehicleID := vin
	vehicleReq := tollspot.AddVehicleRequest{
		VIN:                 &vin,
		Year:                &year,
		VehicleMake:         "Honda",
		VehicleModel:        "Accord",
		VehicleType:         &vehicleType,
		LicensePlate:        "TEST123",
		LicensePlateState:   "CA",
		LicensePlateCountry: "US",
		HostID:              &hostID,
		PartnerVehicleID:    &partnerVehicleID,
	}

	vehicle, err := client.RegisterVehicle(ctx, vehicleReq)
	if err != nil {
		log.Printf("Failed to register vehicle: %v", err)
	} else {
		fmt.Printf("Vehicle registered successfully! ID: %d, Status: %s\n", vehicle.ID, vehicle.Status)
	}

	deRegResult, err := client.DeregisterVehicle(ctx, vehicle.ID, nil)
	if err != nil {
		log.Printf("Failed to deregister  vehicle: %v", err)
	} else {
		fmt.Printf("Vehicle deregistered successfully! ID: %s", deRegResult)
	}
	// Example 3: Get toll charges with filters
	fmt.Println("\n3. Getting toll charges for the last 30 days...")
	fromDate := tollspot.BuildDateFilter(time.Now().AddDate(0, 0, -30)) // 30 days ago
	toDate := tollspot.BuildDateFilter(time.Now())                      // Today

	filters := tollspot.TollChargeFilters{
		PaginationParams: tollspot.PaginationParams{
			Page:  0,
			Limit: 10,
		},
		FromDate: &fromDate,
		ToDate:   &toDate,
	}

	tollCharges, err := client.GetTollCharges(ctx, filters)
	if err != nil {
		log.Printf("Failed to get toll charges: %v", err)
	} else {
		fmt.Printf("Retrieved %d toll charges out of %d total in the last 30 days:\n",
			len(tollCharges.Data), tollCharges.Total)

		var totalAmount float64
		for _, charge := range tollCharges.Data {
			fmt.Printf("  - ID: %d, Amount: $%.2f, Location: %s, Agency: %s, Date: %s\n",
				charge.ID,
				charge.Amount,
				charge.ExitLocation,
				charge.Agency,
				charge.ExitTime.Format("2006-01-02 15:04"))
			totalAmount += charge.Amount
		}

		if len(tollCharges.Data) > 0 {
			fmt.Printf("  Total shown: $%.2f\n", totalAmount)
		}
	}

	// Example 4: Monitor charges setup example
	fmt.Println("\n4. Toll monitoring setup example - FAIL...")

	tripStart := time.Now()
	tripEnd := time.Now().Add(8 * time.Hour)

	monitorReq := tollspot.MonitorRequest{
		TripStart:        &tripStart,
		TripEnd:          tripEnd,
		PartnerVehicleID: partnerVehicleID,
		HostID:           hostID,
	}

	monitorResp, err := client.MonitorCharges(ctx, monitorReq)
	if err != nil {
		log.Printf("Failed to set up monitoring: %v", err)
	} else {
		fmt.Printf("Monitoring set up successfully! Monitor ID: %d\n", monitorResp.ID)
	}

	// Example 4: Monitor charges setup example
	fmt.Println("\n4. Toll monitoring setup example - SUCCESS...")

	monitorReq = tollspot.MonitorRequest{
		TripStart:        &tripStart,
		TripEnd:          tripEnd,
		PartnerVehicleID: "ES9TN910AFSWWG449",
		HostID:           "host_example_123",
	}

	monitorResp1, err := client.MonitorCharges(ctx, monitorReq)
	if err != nil {
		log.Printf("Failed to set up monitoring: %v", err)
	} else {
		fmt.Printf("Monitoring set up successfully! Monitor ID: %d\n", monitorResp1.ID)
	}

	// Example 5: Date handling demonstration
	fmt.Println("\n5. Date handling examples...")
	today := time.Now()
	yesterday := today.AddDate(0, 0, -1)

	todayStr := tollspot.BuildDateFilter(today)
	yesterdayStr := tollspot.BuildDateFilter(yesterday)

	fmt.Printf("Today in API format: %s\n", todayStr)
	fmt.Printf("Yesterday in API format: %s\n", yesterdayStr)

	// Parse back
	parsedToday, err := tollspot.ParseDateFilter(todayStr)
	if err != nil {
		log.Printf("Failed to parse date: %v", err)
	} else {
		fmt.Printf("Parsed today back to time.Time: %s\n", parsedToday.Format("2006-01-02"))
	}

}

// Helper function to safely display integer pointers
func getIntValue(i *int) string {
	if i == nil {
		return "N/A"
	}
	return fmt.Sprintf("%d", *i)
}
