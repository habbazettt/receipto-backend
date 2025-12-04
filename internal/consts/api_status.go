package consts

type APIStatus int

const (
	// General Success
	StatusOK APIStatus = 1000

	// General Errors
	StatusBadRequest          APIStatus = 2000
	StatusUnauthorized        APIStatus = 2001
	StatusForbidden           APIStatus = 2002
	StatusNotFound            APIStatus = 2003
	StatusConflict            APIStatus = 2004
	StatusTooManyRequests     APIStatus = 2005
	StatusInternalServerError APIStatus = 2500

	// Auth-related
	StatusAuthInvalidCredentials APIStatus = 3000
	StatusAuthTokenExpired       APIStatus = 3001
	StatusAuthTokenInvalid       APIStatus = 3002
	StatusAuthProviderError      APIStatus = 3003

	// User-related
	StatusUserAlreadyExists APIStatus = 4000
	StatusUserNotFound      APIStatus = 4001

	// Receipt-related
	StatusReceiptUploadFailed APIStatus = 5000
	StatusReceiptOCRFailed    APIStatus = 5001
	StatusReceiptParseFailed  APIStatus = 5002
	StatusReceiptNotFound     APIStatus = 5003
	StatusReceiptDuplicate    APIStatus = 5004

	// Transaction-related
	StatusTransactionNotFound APIStatus = 6000

	// Budget-related
	StatusBudgetNotFound APIStatus = 7000

	// Income-related
	StatusIncomeNotFound APIStatus = 8000

	// Savings goal-related
	StatusSavingsGoalNotFound APIStatus = 9000

	// ML-related
	StatusMLPredictionFailed APIStatus = 10000
)
