package httpx

type resource map[string]string

type response struct {
	success  bool
	message  string
	resource resource
}

func Response(success bool, msg string, resourceBody resource) *response {
	return &response{
		success:  success,
		message:  msg,
		resource: resourceBody,
	}
}
