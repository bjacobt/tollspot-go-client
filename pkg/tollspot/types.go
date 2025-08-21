package tollspot

import (
	"time"
)

// Error represents a standard API error response
type Error struct {
	Error   string                 `json:"error"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// ValidationError represents a validation error response
type ValidationError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// BadRequest represents a bad request error response
type BadRequest struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// PaginatedTollChargeResponse represents a paginated response containing toll charges
type PaginatedTollChargeResponse struct {
	Total int          `json:"total"`
	Data  []TollCharge `json:"data"`
}

// PaginatedVehicleResponse represents a paginated response containing vehicles
type PaginatedVehicleResponse struct {
	Total int       `json:"total"`
	Data  []Vehicle `json:"data"`
}

// TransactionType represents the type of toll transaction
type TransactionType string

const (
	TransactionTypeParking   TransactionType = "PARKING"
	TransactionTypeTolls     TransactionType = "TOLLS"
	TransactionTypeViolation TransactionType = "VIOLATION"
)

// TollCharge represents a toll charge record
type TollCharge struct {
	ID                  int              `json:"id"`
	PostedTime          time.Time        `json:"posted_time"`
	EntryTime           *time.Time       `json:"entry_time"`
	EntryLocation       *string          `json:"entry_location"`
	ExitTime            time.Time        `json:"exit_time"`
	ExitLocation        string           `json:"exit_location"`
	Amount              float64          `json:"amount"`
	TransactionType     *TransactionType `json:"transaction_type"`
	LicensePlate        *string          `json:"license_plate"`
	LicensePlateState   *string          `json:"license_plate_state"`
	LicensePlateCountry *string          `json:"license_plate_country"`
	TransponderNumber   *string          `json:"transponder_number"`
	Agency              string           `json:"agency"`
	DetectionType       string           `json:"detection_type"`
	TollAccountID       string           `json:"toll_account_id"`
	HostID              *string          `json:"host_id"`
	PartnerVehicleID    *string          `json:"partner_vehicle_id"`
	VehicleID           *int             `json:"vehicle_id"`
	VIN                 *string          `json:"vin"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}

// MonitorRequest represents a request to monitor toll charges for a trip
type MonitorRequest struct {
	TripStart           *time.Time `json:"trip_start"`
	TripEnd             time.Time  `json:"trip_end"`
	PartnerVehicleID    string     `json:"partner_vehicle_id"`
	LicensePlate        *string    `json:"license_plate"`
	LicensePlateState   *string    `json:"license_plate_state"`
	LicensePlateCountry *string    `json:"license_plate_country"`
	HostID              string     `json:"host_id"`
}

// MonitorResponse represents the response from a monitor request
type MonitorResponse struct {
	ID                  int        `json:"id"`
	TripStart           *time.Time `json:"trip_start"`
	TripEnd             time.Time  `json:"trip_end"`
	PartnerVehicleID    string     `json:"partner_vehicle_id"`
	PartnerID           string     `json:"partner_id"`
	LicensePlate        *string    `json:"license_plate"`
	LicensePlateState   *string    `json:"license_plate_state"`
	LicensePlateCountry *string    `json:"license_plate_country"`
	HostID              *string    `json:"host_id"`
}

// VehicleType represents the type of vehicle
type VehicleType string

const (
	VehicleTypeSedan      VehicleType = "SEDAN"
	VehicleTypeSUV        VehicleType = "SUV"
	VehicleTypeTruck      VehicleType = "TRUCK"
	VehicleTypeMotorcycle VehicleType = "MOTORCYCLE"
	VehicleTypeRV         VehicleType = "RV"
	VehicleTypeTrailer    VehicleType = "TRAILER"
)

// VehicleStatus represents the current vehicle registration status
type VehicleStatus string

const (
	VehicleStatusPreRegistered       VehicleStatus = "PRE_REGISTERED"
	VehicleStatusRegistered          VehicleStatus = "REGISTERED"
	VehicleStatusUnregistered        VehicleStatus = "UNREGISTERED"
	VehicleStatusUnregisterScheduled VehicleStatus = "UNREGISTER_SCHEDULED"
)

// AddVehicleRequest represents a request to register a new vehicle
type AddVehicleRequest struct {
	VIN                 *string      `json:"vin"`                   // VIN number (first 12 digits required, last 5 optional)
	Year                *int         `json:"year"`                  // Vehicle year (required if VIN not specified)
	VehicleMake         string       `json:"vehicle_make"`          // Vehicle make (required if VIN not specified)
	VehicleModel        string       `json:"vehicle_model"`         // Vehicle model (required if VIN not specified)
	VehicleColor        *string      `json:"vehicle_color"`         // Vehicle color
	Axles               *string      `json:"axles"`                 // Number of axles (1-10)
	Wheels              *string      `json:"wheels"`                // Number of wheels (2-20)
	Height              *string      `json:"height"`                // Vehicle height in feet (0-20)
	VehicleType         *VehicleType `json:"vehicle_type"`          // Vehicle type (required if VIN not specified)
	InServiceDate       *time.Time   `json:"in_service_date"`       // Date vehicle was put into service
	LicensePlate        string       `json:"license_plate"`         // License plate number (1-8 chars, A-Z0-9)
	LicensePlateState   string       `json:"license_plate_state"`   // State of license plate (2-3 chars, A-Z)
	LicensePlateCountry string       `json:"license_plate_country"` // Country of license plate (2-3 chars, A-Z, default "US")
	TransponderNumber   *string      `json:"transponder_number"`    // Transponder number
	CustomData1         *string      `json:"custom_data1"`          // Custom data for partner use (max 100 chars)
	CustomData2         *string      `json:"custom_data2"`          // Custom data for partner use (max 100 chars)
	PartnerVehicleID    *string      `json:"partner_vehicle_id"`    // Unique partner vehicle ID (max 100 chars)
	HostID              *string      `json:"host_id"`               // Host identifier
}

// Vehicle represents a registered vehicle
type Vehicle struct {
	ID                  int           `json:"id"`                    // Unique TollSpot vehicle identifier (read-only)
	Status              VehicleStatus `json:"status"`                // Current vehicle registration status
	VIN                 *string       `json:"vin"`                   // VIN number (first 12 digits required, last 5 optional)
	Year                *int          `json:"year"`                  // Vehicle year
	VehicleMake         string        `json:"vehicle_make"`          // Vehicle make
	VehicleModel        string        `json:"vehicle_model"`         // Vehicle model
	VehicleColor        *string       `json:"vehicle_color"`         // Vehicle color
	Axles               *string       `json:"axles"`                 // Number of axles (1-10)
	Wheels              *string       `json:"wheels"`                // Number of wheels (2-20)
	Height              *string       `json:"height"`                // Vehicle height in feet (0-20)
	VehicleType         *VehicleType  `json:"vehicle_type"`          // Vehicle type
	InServiceDate       *time.Time    `json:"in_service_date"`       // Date vehicle was put into service
	LicensePlate        string        `json:"license_plate"`         // License plate number (1-8 chars, A-Z0-9)
	LicensePlateState   string        `json:"license_plate_state"`   // State of license plate (2-3 chars, A-Z)
	LicensePlateCountry string        `json:"license_plate_country"` // Country of license plate (2-3 chars, A-Z)
	TransponderNumber   *string       `json:"transponder_number"`    // Transponder number
	CustomData1         *string       `json:"custom_data1"`          // Custom data for partner use (max 100 chars)
	CustomData2         *string       `json:"custom_data2"`          // Custom data for partner use (max 100 chars)
	HostID              string        `json:"host_id"`               // Host identifier
	PartnerVehicleID    string        `json:"partner_vehicle_id"`    // Unique partner vehicle ID
	CreatedAt           time.Time     `json:"created_at"`            // Timestamp when vehicle was created (read-only)
	UpdatedAt           time.Time     `json:"updated_at"`            // Timestamp when vehicle was last updated (read-only)
	DeletedAt           *time.Time    `json:"deleted_at"`            // Timestamp when vehicle was deleted (read-only)
}

// DeregisterVehicleResponse represents the response from deregistering a vehicle
type DeregisterVehicleResponse struct {
	Message string `json:"message"`
}

// Pagination parameters for API requests
type PaginationParams struct {
	Page  int `json:"page"`  // Page number (starts at 0)
	Limit int `json:"limit"` // Max records per page (1-100, default 20)
}

// TollChargeFilters represents query filters for toll charge requests
type TollChargeFilters struct {
	PaginationParams
	FromDate            *string `json:"from_date"`             // Format: MM/DD/YYYY
	ToDate              *string `json:"to_date"`               // Format: MM/DD/YYYY
	HostID              *string `json:"host_id"`               // Filter by host ID
	LicensePlate        *string `json:"license_plate"`         // Filter by license plate (1-8 chars, A-Z0-9)
	LicensePlateState   *string `json:"license_plate_state"`   // Filter by license plate state (2-3 chars, A-Z)
	LicensePlateCountry *string `json:"license_plate_country"` // Filter by license plate country (2-3 chars, A-Z)
	TransponderNumber   *string `json:"transponder_number"`    // Filter by transponder number
}
