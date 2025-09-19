package response

const (
	ErrCodeSuccess      = 20001 // Success
	ErrCodeParamInvalid = 20003
	ErrInvalidToken     = 30001

	// ErrCodeUserHasExists Register
	ErrCodeUserHasExists = 30002

	ErrInvalidOTP       = 30003
	ErrFailSendMail     = 30004
	ErrCodeOtpNotExists = 30006
	ErrInsertOtp        = 30007

	// ErrCodeUserNotExists
	ErrCodeUserOtpNotExists = 40001

	// User Authen
	ErrAuthenFail = 50001
)

// message
var msg = map[int]string{
	ErrCodeSuccess:          "success",
	ErrCodeParamInvalid:     "invalid param",
	ErrInvalidToken:         "invalid token",
	ErrCodeUserHasExists:    "user has exists",
	ErrInvalidOTP:           "Invalid OTP Number",
	ErrFailSendMail:         "Send mail error",
	ErrCodeOtpNotExists:     "OTP not exists",
	ErrInsertOtp:            "Insert OTP error",
	ErrCodeUserOtpNotExists: "User OTP not exists",
	ErrAuthenFail:           "Authentication failed",
}
