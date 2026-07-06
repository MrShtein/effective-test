package errs

type Kind int
type Code int

const (
	Other Kind = iota
	Invalid
	IO
	Exist
	NotExist
	Database
	Validation
	Unanticipated
	InvalidRequest
	TooLargeRequest
)

const (
	JSONSyntaxErrCode Code = iota + 100
	BadlyFormedJSONErrCode
	UnmarshalTypeErrCode
	UnknownFieldErrCode
	EmptyBodyErrCode
	SingleJSONErrCode
	TooLargeRequestErrCode
	UnsupportedMediaTypeErrCode
	UnknownErrCode
)

const (
	InvalidSubscriptionIDErrCode Code = iota + 1000
	EmptyServiceNameErrCode
	TooLongServiceNameErrCode
	InvalidServiceNameErrCode
	InvalidSubscriptionPriceErrCode
	InvalidSubscriptionUserIDErrCode
	EmptySubscriptionStartDateErrCode
	InvalidSubscriptionStartDateErrCode
	InvalidSubscriptionEndDateErrCode
	InvalidSubscriptionPeriodErrCode
	SubscriptionAlreadyExistsErrCode
	SubscriptionNotFoundErrCode
	InvalidLimitErrCode
	InvalidOffsetErrCode
)

const (
	UnknownFieldErrMsg = "unknown field in json: %s"
	UnknownErrMsg      = "something went wrong"

	InvalidSubscriptionIDErrMsg        = "invalid subscription_id"
	EmptyServiceNameErrMsg             = "service_name is required"
	TooLongServiceNameErrMsg           = "service_name cannot be longer than 100 characters"
	InvalidServiceNameErrMsg           = "service_name is invalid"
	InvalidSubscriptionPriceErrMsg     = "price must be between 1 and 1000000"
	InvalidSubscriptionUserIDErrMsg    = "invalid user_id"
	EmptySubscriptionStartDateErrMsg   = "start_date is required"
	InvalidSubscriptionStartDateErrMsg = "start_date must be in MM-YYYY format"
	InvalidSubscriptionEndDateErrMsg   = "end_date must be in MM-YYYY format"
	InvalidSubscriptionPeriodErrMsg    = "end_date must be greater than or equal to start_date"
	SubscriptionAlreadyExistsErrMsg    = "subscription already exists"
	SubscriptionNotFoundErrMsg         = "subscription not found"
	InvalidLimitErrMsg                 = "limit must be between 1 and 100"
	InvalidOffsetErrMsg                = "offset must be greater than or equal to 0"
)

type Error struct {
	kind      Kind
	code      Code
	parameter string
	msg       string
}

func New(kind Kind, code Code, parameter string, msg string) *Error {
	return &Error{
		kind:      kind,
		code:      code,
		parameter: parameter,
		msg:       msg,
	}
}

func (e *Error) Error() string {
	return e.msg
}

func (e *Error) Kind() Kind {
	return e.kind
}

func (e *Error) Parameter() string {
	return e.parameter
}

func (e *Error) Code() Code {
	return e.code
}
