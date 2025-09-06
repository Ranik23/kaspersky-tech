package dto



type PostEnqueueRequest struct {
	ID			string			`json:"id"`
	Payload 	string			`json:"payload"`
	MaxRetries 	int				`json:"max_retries"`
}

type GetHealthCheckRequest struct {
	ID string				`json:"id"`
}