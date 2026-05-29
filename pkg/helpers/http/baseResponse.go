package http

type BaseResponse[V any] struct {
	Error   string
	Data    V
	Success bool
}

func (r *BaseResponse[V]) SetError(err error) {
	r.Error = err.Error()
}

func (r *BaseResponse[V]) SetSuccess(val bool) {
	r.Success = val
}

type BaseResponseWithoutObject struct {
	Success bool
	Error   string
}

func (r *BaseResponseWithoutObject) SetError(err error) {
	r.Error = err.Error()
}

func (r *BaseResponseWithoutObject) SetSuccess(val bool) {
	r.Success = val
}

type BaseResponseWithPagination[V any] struct {
	BaseResponse[V]
	Count   int
	PerPage int
	Page    int
}
