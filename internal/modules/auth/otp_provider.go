package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	msg91BaseURL          = "https://api.msg91.com/api/v5/otp"
	msg91VerifyURL        = "https://control.msg91.com/api/v5/otp/verify"
	defaultHTTPTimeout    = 10 * time.Second
	maxMSG91ResponseBytes = 1 << 20 // 1 MB
)

type OTPProvider interface {
	SendOTP(ctx context.Context, phoneE164 string, templateID string) (string, error)
	VerifyOTP(ctx context.Context, phoneE164 string, otpCode string, providerRequestID string) (bool, error)
}

type MSG91Provider struct {
	authKey    string
	httpClient *http.Client
}

func NewMSG91Provider(authKey string) *MSG91Provider {
	return &MSG91Provider{
		authKey: strings.TrimSpace(authKey),
		httpClient: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

type msg91Response struct {
	Type      string `json:"type"`
	Message   any    `json:"message"`
	RequestID string `json:"request_id"`
}

// SendOTP sends OTP using MSG91.
//
// Note:
// - phoneE164 should be like "+919876543210".
// - MSG91 usually expects mobile as "919876543210", without "+".
// - authkey is passed as header to avoid leaking secrets in URL logs.
func (p *MSG91Provider) SendOTP(ctx context.Context, phoneE164 string, templateID string) (string, error) {
	if strings.TrimSpace(p.authKey) == "" {
		return "", fmt.Errorf("msg91 auth key is empty")
	}

	mobile := normalizeMSG91Mobile(phoneE164)
	if mobile == "" {
		return "", fmt.Errorf("msg91 mobile number is empty")
	}

	templateID = strings.TrimSpace(templateID)
	if templateID == "" {
		return "", fmt.Errorf("msg91 template id is empty")
	}

	u, err := url.Parse(msg91BaseURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse msg91 send url: %w", err)
	}

	q := u.Query()
	q.Set("template_id", templateID)
	q.Set("mobile", mobile)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to create msg91 send request: %w", err)
	}

	req.Header.Set("authkey", p.authKey)
	req.Header.Set("Accept", "application/json")

	var result msg91Response
	if err := p.doJSON(req, &result); err != nil {
		return "", fmt.Errorf("msg91 send otp failed: %w", err)
	}

	if strings.EqualFold(result.Type, "error") {
		return "", fmt.Errorf("msg91 send otp error: %v", result.Message)
	}

	if !strings.EqualFold(result.Type, "success") {
		return "", fmt.Errorf("msg91 send otp unexpected response type: %s", result.Type)
	}

	// Some MSG91 responses may not return request_id.
	// It is okay to store empty provider_request_id if your DB allows nullable/empty.
	return result.RequestID, nil
}

// VerifyOTP verifies OTP using MSG91.
//
// Returns:
// - true, nil  => OTP verified
// - false, nil => OTP invalid/expired/not verified
// - false, err => provider/network/config issue
func (p *MSG91Provider) VerifyOTP(
	ctx context.Context,
	phoneE164 string,
	otpCode string,
	providerRequestID string,
) (bool, error) {
	if strings.TrimSpace(p.authKey) == "" {
		return false, fmt.Errorf("msg91 auth key is empty")
	}

	mobile := normalizeMSG91Mobile(phoneE164)
	if mobile == "" {
		return false, fmt.Errorf("msg91 mobile number is empty")
	}

	otpCode = strings.TrimSpace(otpCode)
	if otpCode == "" {
		return false, nil
	}

	u, err := url.Parse(msg91VerifyURL)
	if err != nil {
		return false, fmt.Errorf("failed to parse msg91 verify url: %w", err)
	}

	q := u.Query()
	q.Set("otp", otpCode)
	q.Set("mobile", mobile)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, fmt.Errorf("failed to create msg91 verify request: %w", err)
	}

	req.Header.Set("authkey", p.authKey)
	req.Header.Set("Accept", "application/json")

	var result msg91Response
	if err := p.doJSON(req, &result); err != nil {
		return false, fmt.Errorf("msg91 verify otp failed: %w", err)
	}

	if strings.EqualFold(result.Type, "success") {
		return true, nil
	}

	if strings.EqualFold(result.Type, "error") {
		// Usually wrong/expired OTP comes as an error response from provider.
		// Service layer will convert false into AUTH_OTP_INVALID / attempts logic.
		return false, nil
	}

	return false, nil
}

func (p *MSG91Provider) doJSON(req *http.Request, dst any) error {
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMSG91ResponseBytes))
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("unexpected status code %d from msg91: %s", resp.StatusCode, safeBodyPreview(body))
	}

	if len(body) == 0 {
		return fmt.Errorf("empty response from msg91")
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return fmt.Errorf("failed to decode msg91 response: %w", err)
	}

	return nil
}

func normalizeMSG91Mobile(phoneE164 string) string {
	phone := strings.TrimSpace(phoneE164)
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")

	if strings.HasPrefix(phone, "+") {
		phone = phone[1:]
	}

	return phone
}

func safeBodyPreview(body []byte) string {
	const maxPreview = 300

	if len(body) <= maxPreview {
		return string(body)
	}

	return string(body[:maxPreview]) + "..."
}

// mock provider for local development.
// Never use this in production.
type mockOTPProvider struct {
	validOTP string
}

func NewMockOTPProvider(validOTP string) OTPProvider {
	if strings.ToLower(os.Getenv("APP_ENV")) == "production" {
		panic("mock OTP provider is not allowed in production environment")
	}
	validOTP = strings.TrimSpace(validOTP)
	if validOTP == "" {
		validOTP = "123456"
	}

	return &mockOTPProvider{
		validOTP: validOTP,
	}
}

func (m *mockOTPProvider) SendOTP(ctx context.Context, phoneE164 string, templateID string) (string, error) {
	return "mock_request_id", nil
}

func (m *mockOTPProvider) VerifyOTP(
	ctx context.Context,
	phoneE164 string,
	otpCode string,
	providerRequestID string,
) (bool, error) {
	return strings.TrimSpace(otpCode) == m.validOTP, nil
}