package dvla

type VehicleRequest struct {
	RegistrationNumber string `json:"registrationNumber"`
}

type Vehicle struct {
	RegistrationNumber           string `json:"registrationNumber"`
	ArtEndDate                   string `json:"artEndDate"`
	Co2Emissions                 int    `json:"co2Emissions"`
	EngineCapacity               int    `json:"engineCapacity"`
	MonthOfFirstRegistration     string `json:"monthOfFirstRegistration"`
	MonthOfFirstDvlaRegistration string `json:"monthOfFirstDvlaRegistration"`
	EuroStatus                   string `json:"euroStatus"`
	MarkedForExport              bool   `json:"markedForExport"`
	FuelType                     string `json:"fuelType"`
	MotStatus                    string `json:"motStatus"`
	MotExpiryDate                string `json:"motExpiryDate"`
	RevenueWeight                int    `json:"revenueWeight"`
	TaxDueDate                   string `json:"taxDueDate"`
	TaxStatus                    string `json:"taxStatus"`
	Colour                       string `json:"colour"`
	Make                         string `json:"make"`
	TypeApproval                 string `json:"typeApproval"`
	WheelPlan                    string `json:"wheelPlan"`
	YearOfManufacture            int    `json:"yearOfManufacture"`
	DateOfLastV5CIssued          string `json:"dateOfLastV5CIssued"`
	RealDrivingEmissions         string `json:"realDrivingEmissions"`
	AutomatedVehicle             bool   `json:"automatedVehicle"`
}
