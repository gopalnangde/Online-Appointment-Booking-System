package constants

// Success messages
const (
	MsgRegistrationSuccess = "User registered successfully"
	MsgLoginSuccess        = "Login successful"
	MsgProfileFetched      = "Profile fetched successfully"
	MsgOTPSent             = "Verification OTP sent successfully to your email"
	MsgOTPValid            = "OTP verified successfully"
	MsgPasswordResetOk     = "Password updated successfully. You can now login with your new password."
)

// Error messages
const (
	MsgEmailExists         = "Email already exists"
	MsgPhoneExists         = "Phone number already exists"
	MsgInvalidCredentials  = "Invalid email or password"
	MsgUserNotFound        = "No account found with this email address"
	MsgInvalidOTP          = "Invalid or expired OTP code"
	MsgOTPExpired          = "OTP code has expired. Please request a new one."
	MsgOTPAlreadyUsed      = "This OTP code has already been used"
	MsgInvalidRequestBody  = "Invalid request body"
	MsgValidationFailed    = "Validation failed"
	MsgInternalServerError = "Something went wrong"
	MsgUnauthorized        = "Unauthorized access"
	MsgForbidden           = "You do not have permission to access this resource"
	MsgTokenMissing        = "Authorization token is required"
	MsgTokenInvalid        = "Invalid or expired token"
	MsgInvalidTokenFormat  = "Authorization header format must be Bearer {token}"
	MsgInvalidRole         = "Role must be either Customer or ServiceProvider"
)
