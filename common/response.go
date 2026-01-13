package common

type ResponseJSON struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
	Errors  []string    `json:"errors,omitempty"`
}

func NewResponseJSONSuccess(data interface{}) *ResponseJSON {
	return &ResponseJSON{
		Status:  true,
		Message: "Success",
		Data:    data,
	}
}

func NewResponseJSONError(err error, data interface{}) (int, *ResponseJSON) {
	extractedError := ExtractError(err)

	var info []string

	info = append(info, extractedError.GetCode())
	info = append(info, extractedError.GetInfo()...)

	return extractedError.GetHttpStatus(), &ResponseJSON{
		Status:  false,
		Message: extractedError.GetMessage(),
		Data:    data,
		Errors:  info,
	}
}
