// Package comparison defines the paired simulated carrier API.
package comparison

type Parcel struct {
	Grams int64 `json:"weightGrams"`
}

type Request struct {
	Baseline     []Parcel `json:"baseline"`
	Consolidated []Parcel `json:"consolidated"`
}

type Response struct {
	Simulated    bool   `json:"simulated"`
	Currency     string `json:"currency"`
	Carrier      string `json:"carrierName"`
	Baseline     int64  `json:"baselineOre"`
	Consolidated int64  `json:"consolidatedOre"`
}
