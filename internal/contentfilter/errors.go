package contentfilter

type (
	RejectedError struct {
		Rejection Rejection
	}
)

func (e *RejectedError) Error() string {
	return e.Rejection.Reason
}
