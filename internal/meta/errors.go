package meta

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	ExitCodeSuccess  = 0
	ExitCodeAPIError = 1
	ExitCodeUsage    = 2
)

const (
	MetaCodeTokenExpired      = 190
	MetaSubcodeExpiredSession = 463
	MetaCodePermission        = 200
	MetaCodeTemporary         = 1
	MetaCodeAPITemporary      = 2
)

type CLIError struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable"`
	ExitCode  int    `json:"-"`
}

func (e *CLIError) Error() string {
	return fmt.Sprintf("meta api error %d: %s", e.Code, e.Message)
}

func NormalizeError(respBody []byte, statusCode int) *CLIError {
	var metaResp MetaErrorResponse
	if err := json.Unmarshal(respBody, &metaResp); err != nil {
		if statusCode >= 400 {
			return &CLIError{
				Code:      statusCode,
				Message:   fmt.Sprintf("HTTP %d with unparseable response", statusCode),
				Retryable: statusCode >= 500,
				ExitCode:  ExitCodeAPIError,
			}
		}
		return nil
	}

	if metaResp.Error.Code == 0 && metaResp.Error.Message == "" {
		return nil
	}

	cliErr := &CLIError{
		Code: metaResp.Error.Code,
		ExitCode: func() int {
			if statusCode == 400 {
				return ExitCodeUsage
			}
			return ExitCodeAPIError
		}(),
	}

	if metaResp.Error.IsTransient || metaResp.Error.Code == MetaCodeTemporary || metaResp.Error.Code == MetaCodeAPITemporary {
		cliErr.Retryable = true
	}

	switch {
	case metaResp.Error.Code == MetaCodeTokenExpired && metaResp.Error.Subcode == MetaSubcodeExpiredSession:
		cliErr.Message = "token expired, please re-authenticate"
	case metaResp.Error.Code == MetaCodePermission:
		cliErr.Message = fmt.Sprintf("permission denied: %s", metaResp.Error.Message)
	default:
		cliErr.Message = metaResp.Error.Message
	}

	return cliErr
}

func IsRetryableHTTPError(statusCode int) bool {
	switch statusCode {
	case 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

func ParseRateUsageHeader(header string) float64 {
	if header == "" {
		return 0
	}

	var usage struct {
		CallCount    float64 `json:"call_count"`
		TotalCPUTime float64 `json:"total_cputime"`
		TotalTime    float64 `json:"total_time"`
	}

	decoder := json.NewDecoder(strings.NewReader(header))
	decoder.UseNumber()
	if err := json.Unmarshal([]byte(header), &usage); err != nil {
		return 0
	}

	max := usage.CallCount
	if usage.TotalCPUTime > max {
		max = usage.TotalCPUTime
	}
	if usage.TotalTime > max {
		max = usage.TotalTime
	}
	return max
}
