package commons

import "github.com/gofiber/fiber/v2"

type ErrorCode int

const (
	OtherError                             ErrorCode = 50000
	BadRequestError                        ErrorCode = 40000
	UnauthorizedError                      ErrorCode = 40100
	ForbiddenError                         ErrorCode = 40300
	NotFoundError                          ErrorCode = 40400
	TooManyRequestsError                   ErrorCode = 42900
	BadRequestAddError                     ErrorCode = 40004
	BadRequestUpdateError                  ErrorCode = 40005
	ValidationError                        ErrorCode = 40006
	QuoteStatusAlreadyUpdated              ErrorCode = 40007
	ExpiryTimeMoreThanMaxValueError        ErrorCode = 40008
	ExpiryTimeLessThanMinValueError        ErrorCode = 40009
	InvalidCurrency                        ErrorCode = 40010
	QuantityLessThanMinValueError          ErrorCode = 40011
	QuantityMoreThanMaxValueError          ErrorCode = 40012
	InvalidFeeAmount                       ErrorCode = 40013
	InvalidTimeFormat                      ErrorCode = 40014
	InvalidStatus                          ErrorCode = 40015
	InvalidNetwork                         ErrorCode = 40016
	InvalidPayload                         ErrorCode = 40017
	QuoteStatusNotAllowedToSettle          ErrorCode = 40018
	InvalidAddressFormat                   ErrorCode = 40019
	InsufficientBalanceToken               ErrorCode = 40020
	InsufficientBalanceNativeToken         ErrorCode = 40021
	LiminalTransactionCancelledOrFailed    ErrorCode = 40022
	InvalidRecipientAddressMustBeEmpty     ErrorCode = 40023
	InvalidRecipientBankAddressMustBeEmpty ErrorCode = 40024
	ValidationErrorFiat                    ErrorCode = 40025
	ValidationErrorCrypto                  ErrorCode = 40026

	UnauthorizeInvalidSignature      ErrorCode = 40101
	UnauthorizeMissingSignatureError ErrorCode = 40102
	UnauthorizeMissingTimestampError ErrorCode = 40103
	UnauthorizeMissingClientKeyError ErrorCode = 40104
	UnauthorizedPartner              ErrorCode = 40105

	UnauthorizedMissingServiceAuthorizationKeyError ErrorCode = 40106
	UnauthorizedInvalidServiceAuthorizationKeyError ErrorCode = 40107

	NotFoundQuoteDetail  ErrorCode = 404001
	NotFoundPartnerInfo  ErrorCode = 404002
	NotFoundPartnerPairs ErrorCode = 404003
	NotFoundBankInfo     ErrorCode = 404004

	InternalServerGetPricingError ErrorCode = 50001
	NotFoundPricing               ErrorCode = 40402
	NotFoundRedis                 ErrorCode = 40403

	QuoteStatusExpired          ErrorCode = 40901
	QuoteStatusAlreadyProcessed ErrorCode = 40902
	DuplicateRequest            ErrorCode = 40903
	DuplicateUniqueField        ErrorCode = 40904

	RefreshQuoteExpiryNotMeetRequirement ErrorCode = 42201
	DisbursementRetrialTryAgain          ErrorCode = 42202
)

func (e ErrorCode) Error() string {
	return e.String()
}

func (ec ErrorCode) String() string {
	switch ec {
	case BadRequestError:
		return "Bad Request"
	case UnauthorizedError:
		return "Unauthorized"
	case ForbiddenError:
		return "Forbidden"
	case NotFoundError:
		return "Not Found"
	case TooManyRequestsError:
		return "Too Many Requests"
	case UnauthorizeMissingSignatureError:
		return "X-SIGNATURE Header is Required"
	case UnauthorizeMissingTimestampError:
		return "X-TIMESTAMP Header is Required"
	case UnauthorizeMissingClientKeyError:
		return "X-CLIENT-KEY Header is Required"
	case UnauthorizedMissingServiceAuthorizationKeyError:
		return "service-authorization Header is Required"
	case UnauthorizeInvalidSignature:
		return "Unauthorized Invalid Signature"
	case NotFoundQuoteDetail:
		return "Quote Not Found"
	case InternalServerGetPricingError:
		return "Get Pricing Data Error"
	case BadRequestAddError:
		return "Request Add Data Error"
	case BadRequestUpdateError:
		return "Request Update Data Error"
	case NotFoundPricing:
		return "Pricing Not Found"
	case NotFoundBankInfo:
		return "Not Found Bank Info"
	case NotFoundRedis:
		return "Redis Data Not Found"
	case ValidationError:
		return "Validation Error: Field Not Meet Requirement"
	case UnauthorizedPartner:
		return "Partner Unauthorize"
	case UnauthorizedInvalidServiceAuthorizationKeyError:
		return "Validation Error: Invalid Service Authorization Key"
	case NotFoundPartnerInfo:
		return "Partner Info Not Found"
	case NotFoundPartnerPairs:
		return "Partner Pair Not Found"
	case QuoteStatusAlreadyUpdated:
		return "Quote Status Already Updated"
	case ExpiryTimeMoreThanMaxValueError:
		return "Expiry time is greater than max value"
	case ExpiryTimeLessThanMinValueError:
		return "Expiry time is less than min value"
	case InvalidCurrency:
		return "Currency is not valid"
	case QuantityMoreThanMaxValueError:
		return "Quantity is more than max value"
	case QuantityLessThanMinValueError:
		return "Quantity is less than min value"
	case InvalidFeeAmount:
		return "Fee Amount is Invalid"
	case InvalidTimeFormat:
		return "Field for time is in invalid format"
	case QuoteStatusAlreadyProcessed:
		return "Quote Status Already Processed"
	case QuoteStatusExpired:
		return "Quote Status Already Expired"
	case RefreshQuoteExpiryNotMeetRequirement:
		return "Refresh quote expiry time does not meet requirement"
	case DisbursementRetrialTryAgain:
		return "Disbursement is still in process, please try again in a few minutes"
	case InvalidStatus:
		return "Validation Error: Invalid Status"
	case InvalidNetwork:
		return "Invalid Network"
	case InvalidPayload:
		return "Invalid Payload"
	case QuoteStatusNotAllowedToSettle:
		return "Quote Status Must be Accepted in order to be Settled"
	case InvalidAddressFormat:
		return "Invalid Recipient Address Format"
	case DuplicateRequest:
		return "Duplicate Request Quote Locked"
	case DuplicateUniqueField:
		return "Unique Value Field Already in Use"
	case InsufficientBalanceToken:
		return "Insufficient Balance Token"
	case InsufficientBalanceNativeToken:
		return "Inssuficient Balance Native Token"
	case LiminalTransactionCancelledOrFailed:
		return "Transaction Cancelled or Failed by Liminal"
	case InvalidRecipientAddressMustBeEmpty:
		return "Recipient Address Must Be Empty"
	case InvalidRecipientBankAddressMustBeEmpty:
		return "Recipient Bank Address Must Be Empty"
	default:
		return "Internal Server Error"
	}
}

func (ec ErrorCode) StatusCode() int {
	switch ec {
	case UnauthorizedError, UnauthorizeInvalidSignature, UnauthorizeMissingSignatureError, UnauthorizeMissingTimestampError, UnauthorizeMissingClientKeyError, UnauthorizedPartner, UnauthorizedMissingServiceAuthorizationKeyError, UnauthorizedInvalidServiceAuthorizationKeyError:
		return fiber.StatusUnauthorized

	case ForbiddenError:
		return fiber.StatusForbidden

	case BadRequestError, InvalidRecipientAddressMustBeEmpty, InvalidRecipientBankAddressMustBeEmpty, InvalidAddressFormat, InvalidPayload, InvalidFeeAmount, BadRequestUpdateError, BadRequestAddError, ValidationError, QuoteStatusAlreadyUpdated, ExpiryTimeMoreThanMaxValueError, ExpiryTimeLessThanMinValueError, QuantityLessThanMinValueError, QuantityMoreThanMaxValueError, InvalidTimeFormat, InvalidCurrency, InvalidStatus, InvalidNetwork, QuoteStatusNotAllowedToSettle, InsufficientBalanceNativeToken, InsufficientBalanceToken, LiminalTransactionCancelledOrFailed:
		return fiber.StatusBadRequest

	case TooManyRequestsError:
		return fiber.StatusTooManyRequests

	case NotFoundError, NotFoundBankInfo, NotFoundRedis, NotFoundPricing, NotFoundPartnerPairs, NotFoundPartnerInfo, NotFoundQuoteDetail:
		return fiber.StatusNotFound

	case QuoteStatusExpired, QuoteStatusAlreadyProcessed, DuplicateRequest, DuplicateUniqueField:
		return fiber.StatusConflict

	case RefreshQuoteExpiryNotMeetRequirement, DisbursementRetrialTryAgain:
		return fiber.StatusUnprocessableEntity

	default:
		return fiber.StatusInternalServerError
	}
}

func (ec ErrorCode) Message() string {
	switch ec {
	case UnauthorizedError, UnauthorizeInvalidSignature, UnauthorizeMissingSignatureError, UnauthorizeMissingTimestampError, UnauthorizeMissingClientKeyError, UnauthorizedPartner:
		return "Unauthorized"

	case ForbiddenError:
		return "Forbidden"

	case BadRequestError, InvalidRecipientBankAddressMustBeEmpty, InvalidRecipientAddressMustBeEmpty, InvalidAddressFormat, InvalidPayload, InvalidFeeAmount, BadRequestUpdateError, BadRequestAddError, ValidationError, QuoteStatusAlreadyUpdated, ExpiryTimeLessThanMinValueError, ExpiryTimeMoreThanMaxValueError, InvalidCurrency, InvalidTimeFormat, QuantityLessThanMinValueError, QuantityMoreThanMaxValueError, InvalidStatus, InvalidNetwork, QuoteStatusNotAllowedToSettle, InsufficientBalanceToken, InsufficientBalanceNativeToken, LiminalTransactionCancelledOrFailed:
		return "Bad Request"

	case TooManyRequestsError:
		return "Too Many Requests"

	case NotFoundError, NotFoundBankInfo, NotFoundPartnerPairs, NotFoundPricing, NotFoundPartnerInfo, NotFoundQuoteDetail:
		return "Not Found"

	case QuoteStatusExpired, QuoteStatusAlreadyProcessed, DuplicateRequest, DuplicateUniqueField:
		return "Conflict"

	case RefreshQuoteExpiryNotMeetRequirement, DisbursementRetrialTryAgain:
		return "Unprocessable Entity"

	default:
		return "Internal Server Error"
	}
}
