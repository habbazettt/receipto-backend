package response

// SuccessEnvelope swagger model for successful responses.
// This type is only for API documentation (swag). It mirrors Envelope structure.
//
// swagger:model SuccessEnvelope
type SuccessEnvelope struct {
	// application-level numeric code
	// example: 1000
	Code int `json:"code"`

	// short status string
	// example: OK
	Status string `json:"status"`

	// human-readable message
	// example: registered
	Message string `json:"message,omitempty"`

	// payload for success
	// any object depending on endpoint
	Data interface{} `json:"data,omitempty"`

	// optional metadata (pagination, etc.)
	Meta interface{} `json:"meta,omitempty"`
}

// ErrorEnvelope swagger model for error responses.
//
// swagger:model ErrorEnvelope
type ErrorEnvelope struct {
	// application-level numeric code
	// example: 2000
	Code int `json:"code"`

	// short status string
	// example: ERROR
	Status string `json:"status"`

	// human-readable message
	// example: bad request
	Message string `json:"message,omitempty"`

	// detailed error payload (optional)
	Errors interface{} `json:"errors,omitempty"`
}
