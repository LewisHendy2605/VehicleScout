package dvla

const DefaultBaseURL = "https://driver-vehicle-licensing.api.gov.uk/vehicle-enquiry"

type Config struct {
	APIKey  string
	BaseURL string
}
