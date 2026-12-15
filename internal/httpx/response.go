package httpx

type Response struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	Resource any    `json:"resource"`
}

func ResponseBody(success bool, msg string, resource any) *Response {
	if resource == nil {
		resource = []any{}
	}
	return &Response{
		Success:  success,
		Message:  msg,
		Resource: resource,
	}
}
