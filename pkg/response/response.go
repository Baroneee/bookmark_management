package response

type ErrorResponse struct {
	Error string `json:"error"`
}

type Message struct {
	Message string `json:"message"`
}

var (
	BadRequestResponse  = ErrorResponse{Error: "Invalid Input"}
	InternalErrResponse = ErrorResponse{Error: "Internal Server Error"}
)