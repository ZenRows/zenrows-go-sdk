package scraperapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/zenrows/zenrows-go-sdk/service/api/pkg/problem"
)

// Response struct holds response values of executed requests.
type Response struct {
	// RawResponse is the original `*http.Response` object. Its Body has already been read and closed: use
	// [Response.Body] to get the content. Its Request.URL carries the API key, so avoid logging it.
	// It is left out of JSON, which cannot encode an `*http.Response`.
	RawResponse *http.Response `json:"-"`

	res *resty.Response
}

// Body method returns the HTTP response as `[]byte` slice for the executed request.
func (r *Response) Body() []byte {
	return r.res.Body()
}

// Status method returns the HTTP status string for the executed request.
//
//	Example: 200 OK
func (r *Response) Status() string {
	return r.res.Status()
}

// StatusCode method returns the HTTP status code for the executed request.
//
//	Example: 200
func (r *Response) StatusCode() int {
	return r.res.StatusCode()
}

// Header method returns the response headers
func (r *Response) Header() http.Header {
	return r.res.Header()
}

// String method returns the body of the HTTP response as a `string`.
// It returns an empty string if it is nil or the body is zero length.
func (r *Response) String() string {
	return r.res.String()
}

// Problem method returns the problem description of the HTTP response if any.
func (r *Response) Problem() *problem.Problem {
	if r.IsError() && r.Header().Get("Content-Type") == problem.ContentTypeJSON {
		var prob *problem.Problem
		if err := json.Unmarshal(r.Body(), &prob); err == nil {
			return prob
		}
	}

	return nil
}

// IsNoDataExtracted reports whether the response is Extract's 422 no_data_extracted: Extract
// knows this kind of page but found no data on it. The request is not charged, and the
// client never retries it.
func (r *Response) IsNoDataExtracted() bool {
	return isNoDataExtracted(r.StatusCode(), r.Body())
}

// isNoDataExtracted reports whether a status and body are Extract's 422 no_data_extracted.
// It reads the code from the JSON body whatever the Content-Type, since the retry layer
// sees the raw response.
func isNoDataExtracted(status int, body []byte) bool {
	if status != http.StatusUnprocessableEntity {
		return false
	}
	var payload struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return false
	}
	return strings.EqualFold(payload.Code, "no_data_extracted")
}

// Error method returns the error message of the HTTP response if any.
func (r *Response) Error() error {
	if prob := r.Problem(); prob != nil {
		return prob
	}

	return nil
}

// Time method returns the duration of HTTP response time from the request we sent
// and received a request.
//
// See [Response.ReceivedAt] to know when the client received a response.
func (r *Response) Time() time.Duration {
	return r.res.Time()
}

// ReceivedAt method returns the time we received a response from the server for the request.
func (r *Response) ReceivedAt() time.Time {
	return r.res.ReceivedAt()
}

// Size method returns the HTTP response size in bytes.
func (r *Response) Size() int64 {
	return r.res.Size()
}

// IsSuccess method returns true if HTTP status `code >= 200 and <= 299` otherwise false.
func (r *Response) IsSuccess() bool {
	return r.res.IsSuccess()
}

// IsError method returns true if HTTP status `code >= 400` otherwise false.
func (r *Response) IsError() bool {
	return r.res.IsError()
}

// TargetHeaders method to returns all the response headers that the target page has set, if any. ZenRows Fetch API encodes these headers
// with a "Z-" prefix, so this method filters out all headers that do not have this prefix.
//
// To get all the headers, see the [Response.Headers] field.
func (r *Response) TargetHeaders() http.Header {
	targetPageHeaders := make(http.Header)
	for k, v := range r.Header() {
		if strings.HasPrefix(k, "Z-") {
			targetPageHeaders[k] = v
		}
	}
	return targetPageHeaders
}

// TargetCookies method to returns all the response cookies that the target page has set, if any.
func (r *Response) TargetCookies() []*http.Cookie {
	cookieCount := len(r.Header()["Z-Set-Cookie"])
	if cookieCount == 0 {
		return []*http.Cookie{}
	}
	cookies := make([]*http.Cookie, 0, cookieCount)
	for _, line := range r.Header()["Z-Set-Cookie"] {
		if cookie, err := http.ParseSetCookie(line); err == nil {
			cookies = append(cookies, cookie)
		}
	}
	return cookies
}

// ContentEncoding says how CreditsResponse.Content holds the page.
type ContentEncoding string

const (
	// ContentEncodingUTF8 means Content is the page as text.
	ContentEncodingUTF8 ContentEncoding = "utf8"
	// ContentEncodingBase64 means the page is binary (a screenshot, a PDF) and Content holds it base64-encoded.
	ContentEncodingBase64 ContentEncoding = "base64"
)

// ErrNotCreditsResponse is returned by Response.CreditsResponse when the response is not the body that
// include=credits returns: the request did not set IncludeTypeCredits, or the response is an error.
var ErrNotCreditsResponse = errors.New("response is not an include=credits response")

// CreditsResponse is the body Fetch returns for a successful request with IncludeTypeCredits in
// RequestParameters.Include.
type CreditsResponse struct {
	// Content is the body the same request returns without include, as a string. It stays a string when
	// that body is JSON (Extract, CSSExtractor, Outputs, JSONResponse): unmarshal it yourself. When
	// Encoding is ContentEncodingBase64, it holds the binary body base64-encoded: use Bytes.
	Content string `json:"content"`
	// Encoding says how Content holds the page.
	Encoding ContentEncoding `json:"encoding"`
	// Credits is the number of credits billed for the call, the same value as the X-Request-Credits header.
	Credits int64 `json:"credits"`
}

// Bytes returns the page's bytes, decoding Content when Encoding is ContentEncodingBase64.
func (c *CreditsResponse) Bytes() ([]byte, error) {
	switch c.Encoding {
	case ContentEncodingBase64:
		return base64.StdEncoding.DecodeString(c.Content)
	case ContentEncodingUTF8:
		return []byte(c.Content), nil
	default:
		return nil, fmt.Errorf("unknown content encoding %q", c.Encoding)
	}
}

// CreditsResponse decodes the body of a successful request sent with IncludeTypeCredits in
// RequestParameters.Include. It returns ErrNotCreditsResponse when the response is an error or is not in
// that shape.
func (r *Response) CreditsResponse() (*CreditsResponse, error) {
	if !r.IsSuccess() {
		return nil, ErrNotCreditsResponse
	}

	var payload struct {
		Content  *string         `json:"content"`
		Encoding ContentEncoding `json:"encoding"`
		Credits  *int64          `json:"credits"`
	}
	if err := json.Unmarshal(r.Body(), &payload); err != nil || payload.Content == nil || payload.Credits == nil || payload.Encoding == "" {
		return nil, ErrNotCreditsResponse
	}

	return &CreditsResponse{Content: *payload.Content, Encoding: payload.Encoding, Credits: *payload.Credits}, nil
}
