package response

type GetResponse struct {
	Value   string `json:"value"`
	Address string `json:"address"`
}

type Response struct {
	Status  string `json:"status"`
	Address string `json:"address"`
}
