package model

type Response struct {
	Success      bool `json:"success"`
	Messages     string `json:"messages"`
	ResponseBody any `json:"responsebody"`
}