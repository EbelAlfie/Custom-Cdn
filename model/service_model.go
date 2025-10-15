package model

type ErrorModel struct {
	Status int
	Message string
}

type BaseResponse[data any] struct {
	Data *data `json:"data"`
	Error *ErrorModel `json:"error"`
}