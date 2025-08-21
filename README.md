# TollSpot Go Client

A comprehensive Go client library for the TollSpot API that enables partners to automate toll management operations.

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- TollSpot API key

### Installation

1. **Clone the repository:**
```bash
git clone https://github.com/bjacobt/tollspot-go-client.git
cd tollspot-go-client
```

2. **Initialize the module:**
```bash
go mod init github.com/bjacobt/tollspot-go-client
go mod tidy
```

3. **Set your API key:**
```bash
export TOLLSPOT_API_KEY="your-api-key-here"
export TOLLSPOT_BASE_URL="base_url"
```

4. **Run the example:**
```bash
go run cmd/example/main.go
```

## 📁 Project Structure

```
tollspot-go-client/
├── go.mod                          # Go module definition
├── README.md                       # This file
├── cmd/
│   └── example/
│       └── main.go                 # Example usage
├── pkg/
│   └── tollspot/
│       ├── types.go                # API types and structs
│       └── client.go               # HTTP client implementation
└── examples/                       # Additional examples
    ├── basic-usage/
    └── advanced-usage/
```

## 🔧 Usage

### Basic Example

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/bjacobt/tollspot-go-client/pkg/tollspot"
)

func main() {
    // Initialize client
    client := tollspot.NewClient("your-api-key")
    ctx := context.Background()
    
    // List vehicles
    vehicles, err := client.GetVehicles(ctx, 0, 10)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Found %d vehicles\n", vehicles.Total)
}
```

### Vehicle Registration

```go
vin := "1HGBH41JXMN109186"
year := 2023
vehicleType := tollspot.VehicleTypeSedan

vehicle, err := client.RegisterVehicle(ctx, tollspot.AddVehicleRequest{
    VIN:                 &vin,
    Year:                &year,
    VehicleMake:         "Honda",
    VehicleModel:        "Accord",
    VehicleType:         &vehicleType,
    LicensePlate:        "ABC123",
    LicensePlateState:   "CA",
    LicensePlateCountry: "US",
})
```

### Toll Charge Monitoring

```go
tripStart := time.Now()
tripEnd := time.Now().Add(8 * time.Hour)

monitor, err := client.MonitorCharges(ctx, tollspot.MonitorRequest{
    TripStart:        &tripStart,
    TripEnd:          tripEnd,
    PartnerVehicleID: "vehicle_123",
    HostID:           "host_123",
})
```

### Retrieving Toll Charges

```go
fromDate := tollspot.BuildDateFilter(time.Now().AddDate(0, -1, 0))
toDate := tollspot.BuildDateFilter(time.Now())

charges, err := client.GetTollCharges(ctx, tollspot.TollChargeFilters{
    FromDate: &fromDate,
    ToDate:   &toDate,
    Limit:    50,
})
```

## 🔑 Authentication

Set your API key as an environment variable:

```bash
export TOLLSPOT_API_KEY="your-api-key-here"
```

Or pass it directly to the client:

```go
client := tollspot.NewClient("your-api-key-here")
```

## ⚙️ Configuration Options

```go
client := tollspot.NewClient("api-key",
    tollspot.WithAPIVersion("1.2.0"),
    tollspot.WithBaseURL("https://api.tollspot.com"),
    tollspot.WithHTTPClient(&http.Client{
        Timeout: 60 * time.Second,
    }),
)
```

## 📚 API Methods

### Vehicle Management
- `RegisterVehicle(ctx, AddVehicleRequest) (*Vehicle, error)`
- `DeregisterVehicle(ctx, vehicleID, scheduleTime) (*DeregisterVehicleResponse, error)`
- `GetVehicles(ctx, page, limit) (*PaginatedVehicleResponse, error)`
- `GetAllVehicles(ctx) ([]Vehicle, error)` - Auto-pagination

### Toll Charges
- `GetTollCharges(ctx, TollChargeFilters) (*PaginatedTollChargeResponse, error)`
- `GetAllTollCharges(ctx, TollChargeFilters) ([]TollCharge, error)` - Auto-pagination

### Monitoring
- `MonitorCharges(ctx, MonitorRequest) (*MonitorResponse, error)`

### Utilities
- `BuildDateFilter(time.Time) string` - Convert to MM/DD/YYYY format
- `ParseDateFilter(string) (time.Time, error)` - Parse MM/DD/YYYY format

## 🎯 Examples

### Date Handling
```go
// Build date filters for API
today := tollspot.BuildDateFilter(time.Now())
yesterday := tollspot.BuildDateFilter(time.Now().AddDate(0, 0, -1))

// Parse date from API format
date, err := tollspot.ParseDateFilter("08/21/2025")
```

### Error Handling
```go
vehicles, err := client.GetVehicles(ctx, 0, 20)
if err != nil {
    // Detailed error messages:
    // "API error 401: INVALID_CREDENTIALS - Invalid API key provided"
    fmt.Printf("Error: %v\n", err)
    return
}
```

### Filtering Toll Charges
```go
hostID := "host_123"
licensePlate := "ABC123"
state := "CA"

filters := tollspot.TollChargeFilters{
    HostID:            &hostID,
    LicensePlate:      &licensePlate,
    LicensePlateState: &state,
    PaginationParams: tollspot.PaginationParams{
        Page:  0,
        Limit: 100,
    },
}

charges, err := client.GetAllTollCharges(ctx, filters)
```

## 🏗️ Development

### Building
```bash
# Build the example
go build -o bin/example ./cmd/example

# Run the example
./bin/example
```

### Testing
```bash
# Run tests (if implemented)
go test ./pkg/tollspot

# Format code
go fmt ./...

# Lint code
go vet ./...
```

### Adding New Examples
```bash
# Create a new example
mkdir -p examples/my-example
cat > examples/my-example/main.go << 'EOF'
package main

import (
    "context"
    "log"
    
    "github.com/bjacobt/tollspot-go-client/pkg/tollspot"
)

func main() {
    client := tollspot.NewClient("your-api-key")
    // Your example code here
}
EOF

# Run your example
go run examples/my-example/main.go
```

## 📝 Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `TOLLSPOT_API_KEY` | Your TollSpot API key | Yes |

## 🔧 Customization

### Custom HTTP Client
```go
httpClient := &http.Client{
    Timeout: 60 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:    10,
        IdleConnTimeout: 30 * time.Second,
    },
}

client := tollspot.NewClient("api-key",
    tollspot.WithHTTPClient(httpClient),
)
```

### Custom Base URL (for testing)
```go
client := tollspot.NewClient("api-key",
    tollspot.WithBaseURL("https://sandbox-api.tollspot.com"),
)
```

## 📖 Type Reference

### Vehicle Types
- `VehicleTypeSedan`
- `VehicleTypeSUV`
- `VehicleTypeTruck`
- `VehicleTypeMotorcycle`
- `VehicleTypeRV`
- `VehicleTypeTrailer`

### Vehicle Status
- `VehicleStatusPreRegistered`
- `VehicleStatusRegistered`
- `VehicleStatusUnregistered`
- `VehicleStatusUnregisterScheduled`

### Transaction Types
- `TransactionTypeParking`
- `TransactionTypeTolls`
- `TransactionTypeViolation`

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🔗 Links

- [TollSpot API Documentation](https://docs.tollspot.com)
- [TollSpot Support](mailto:support@tollspot.com)

## 🐛 Issues

If you encounter any issues, please file a bug report on the [GitHub Issues](https://github.com/bjacobt/tollspot-go-client/issues) page.

## 📋 TODO

- [ ] Add comprehensive tests
- [ ] Add more examples
- [ ] Add logging support
- [ ] Add retry logic for failed requests
- [ ] Add webhook support