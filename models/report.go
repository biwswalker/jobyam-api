package models

type InterestedUserReport struct {
	Job            string `json:"job"`
	ManpowerDemand string `json:"manpower_demand"`
	ManpowerSupply string `json:"manpower_supply"`
	User           string `json:"user"`
	Phone          string `json:"phone"`
	CreatedAt      string `json:"created_at"`
}

type JobApplicantReport struct {
	Job            string `json:"job"`
	ManpowerDemand string `json:"manpower_demand"`
	ManpowerSupply string `json:"manpower_supply"`
	User           string `json:"user"`
	Phone          string `json:"phone"`
	CreatedAt      string `json:"created_at"`
	PlanName       string `json:"plan_name"`
}

type ReferralApplicantsReport struct {
	Job            string `json:"job"`
	ManpowerDemand string `json:"manpower_demand"`
	ManpowerSupply string `json:"manpower_supply"`
	User           string `json:"user"`
	Phone          string `json:"phone"`
	CreatedAt      string `json:"created_at"`
	PlanName       string `json:"plan_name"`
	AdvisorName    string `json:"advisor_name"`
	AdvisorNumber  string `json:"advisor_number"`
	AdvisorPayment string `json:"advisor_payment"`
}
