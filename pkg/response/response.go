package response

// ErrorResponse is the JSON shape used for API errors.
type ErrorResponse struct {
	Error string `json:"error"`
}

// Message is the JSON shape used for informational API messages.
type Message struct {
	Message string `json:"message"`
}

var (
	BadRequestResponse  = ErrorResponse{Error: "Invalid Input"}
	InternalErrResponse = ErrorResponse{Error: "Internal Server Error"}
)
