# ZenRows Fetch API Go SDK

This is the Go SDK for interacting with the ZenRows Fetch API, designed to help developers integrate web scraping
capabilities into their Go applications. It simplifies the process of making HTTP requests, handling responses, 
and managing configurations for interacting with the ZenRows Fetch API.

## Introduction

The ZenRows® Fetch API is a versatile tool designed to simplify and enhance the process of extracting data from 
websites. Whether you’re dealing with static or dynamic content, our API provides a range of features to meet your 
scraping needs efficiently.

With Premium Proxies, ZenRows gives you access to over 55 million residential IPs from 190+ countries, 
ensuring 99.9% uptime and highly reliable scraping sessions. Our system also handles advanced fingerprinting, header 
rotation, and IP management, **enabling you to scrape even the most protected sites without needing to manually 
configure these elements**.

ZenRows makes it easy to bypass complex anti-bot measures, handle JavaScript-heavy sites, and interact with web 
elements dynamically — all with the right features enabled.

## Table of Contents

- [Installation](#installation)
- [Getting Started](#getting-started)
- [Usage](#usage)
  - [Client Initialization](#client-initialization)
  - [Sending Requests](#sending-requests)
    - [GET Requests](#get-requests)
    - [POST/PUT Requests](#post-or-put-requests)
  - [Custom Request Parameters](#custom-request-parameters)
  - [Extract](#extract)
    - [Preparing a domain](#preparing-a-domain)
  - [Batch](#batch)
  - [Handling Responses](#handling-responses)
    - [Credits in the response body](#credits-in-the-response-body)
- [Configuration Options](#configuration-options)
- [Error Handling](#error-handling)
- [Examples](#examples)
  - [Concurrency](#concurrency)
  - [Retrying](#retrying)
- [Contributing](#contributing)
- [License](#license)

## Installation

To install the SDK, run:

```bash
go get github.com/zenrows/zenrows-go-sdk/service/api
```

## Getting Started

To use the SDK, you need a ZenRows API key. You can find your API key in the 
ZenRows [dashboard](https://app.zenrows.com/builder?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk).

## Usage

### Client Initialization

Initialize the ZenRows client with your API key by either using the `WithAPIKey` client option or setting
the `ZENROWS_API_KEY` environment variable:

```go
import (
    "context"
    scraperapi "github.com/zenrows/zenrows-go-sdk/service/api"
)

client := scraperapi.NewClient(
    scraperapi.WithAPIKey("YOUR_API_KEY"),
)
```

### Sending Requests

#### GET Requests

`client.Fetch()` is available as an alias for `client.Get()`, for parity with the other ZenRows SDKs — both call the same endpoint.

```go
response, err := client.Get(context.Background(), "https://httpbin.io/anything", nil)
if err != nil {
    // handle error
}

if err = response.Error(); err != nil {
    // handle error
}

fmt.Println("Response Body:", string(response.Body()))
```

#### POST or PUT Requests

```go
body := map[string]string{"key": "value"}
response, err := client.Post(context.Background(), "https://httpbin.io/anything", nil, body)
if err != nil {
    // handle error
}

if err = response.Error(); err != nil {
    // handle error
}

fmt.Println("Response Body:", string(response.Body()))
```

### Custom Request Parameters

You can customize your requests using `RequestParameters` to modify the behavior of the scraping engine:

```go
params := &scraperapi.RequestParameters{
    JSRender:          true,
    UsePremiumProxies: true,
    ProxyCountry:      "US",
}

response, err := client.Get(context.Background(), "https://httpbin.io/anything", params)
if err != nil {
    // handle error
}

if err = response.Error(); err != nil {
    // handle error
}

fmt.Println("Response Body:", response.String())
```

### Extract

[Extract](https://docs.zenrows.com/extract/introduction?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk) runs a page through ZenRows' AI-powered structured extraction instead of returning raw HTML. Use `client.Extract()` — it's the same request as `Get()`/`Fetch()`, with `params.Extract` set for you (defaults to `scraperapi.ExtractModeAuto` when left empty; other values are `ExtractModeNative` and `ExtractModeStandard`).

```go
response, err := client.Extract(context.Background(), "https://httpbin.io/anything", nil) // extract: "auto"
// response, err := client.Extract(context.Background(), url, &scraperapi.RequestParameters{Extract: scraperapi.ExtractModeNative})
if err != nil {
    // handle error
}

fmt.Println("Response Body:", string(response.Body()))
```

`Extract()` also sends [Adaptive Stealth Mode](https://docs.zenrows.com/fetch/features/adaptive-stealth-mode?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk) (`mode=auto`) by default, except when you set `JSRender` or `UsePremiumProxies`: the API rejects either combined with Adaptive Stealth Mode, so your fixed configuration is sent as is. Set `DisableAdaptiveStealth` to turn it off entirely.

Extract works on any prepared domain (you can prepare one yourself with `POST /v1/extract/prepared-domains`). A `403` with problem code `REQS007` means Extract can't extract this page. Check `reason` in the problem body when present (`response.Problem().Reason`); older responses may not carry it:

- `domain_not_prepared`: prepare the domain with `client.PrepareDomain()` (see below), poll `client.PreparedDomainStatus()` until `Status` is `"ready"`, then retry.
- `page_not_recognised`: the domain is served, but this page isn't one Extract extracts (a home, search, login or category page). Try a product, article or listing page, or retry once in a few minutes. Preparing the domain again changes nothing.
- `domain_not_enabled`: preparing doesn't help. Use `CSSExtractor`, or contact support.

```go
response, err := client.Extract(context.Background(), url, nil)
if err != nil {
    // handle error
}
if prob := response.Problem(); prob != nil && prob.Code == "REQS007" {
    switch prob.Reason {
    case "domain_not_prepared":
        // client.PrepareDomain(...), then poll client.PreparedDomainStatus(...)
    case "page_not_recognised":
        // try a product, article or listing page
    case "domain_not_enabled":
        // use CSSExtractor, or contact support
    }
}
```

The legacy `402` with problem code `AUTH010` means the domain isn't enabled. `Extract()` returns both responses to you as is, in one request, and never retries them with autoparse. `DisableAutoparseFallback` is deprecated and has no effect.

#### Preparing a domain

`client.PrepareDomain(ctx, domain, exampleURLs)` submits a domain for Extract (`POST /v1/extract/prepared-domains`), and `client.PreparedDomainStatus(ctx, domain)` reads where it is (`GET /v1/extract/prepared-domains/{domain}`). Both return the parsed `*scraperapi.PreparedDomainStatus`. Pass the domain without a scheme and 1 to 5 example URLs on that domain.

One example URL works; we recommend 3 or more of the same page type (e.g. 3 product pages), because Extract compares pages of one type to check the fields it found and fill in fields one page is missing. Several page types can share the 5 (e.g. 3 product pages + 2 search-result pages).

These calls cost no credits, and the client's retry settings don't apply to them.

Preparation takes minutes, and the client does not wait for it. Poll the status until it is no longer `"preparing"`:

```go
ctx := context.Background()
status, err := client.PrepareDomain(ctx, "www.scrapingcourse.com", []string{
    // three pages of one page type: product pages
    "https://www.scrapingcourse.com/ecommerce/product/abominable-hoodie/",
    "https://www.scrapingcourse.com/ecommerce/product/adrienne-trek-jacket/",
    "https://www.scrapingcourse.com/ecommerce/product/aeon-capri/",
})
for err == nil && status.Status == "preparing" {
    time.Sleep(30 * time.Second)
    status, err = client.PreparedDomainStatus(ctx, "www.scrapingcourse.com")
}

var perr *scraperapi.PreparedDomainError
if errors.As(err, &perr) {
    // e.g. 409 in_progress, 429 out_of_allowance or domain_rejection_limit, 503 overloaded
    fmt.Println(perr.StatusCode, perr.Code, perr.Detail)
} else if err == nil {
    fmt.Println(status.Status) // "ready" or "failed" (see status.Failure)
}
```

An empty or whitespace-only domain returns an `InvalidParameterError` before any request.

Both methods return a `*scraperapi.PreparedDomainError` on an error answer, with `StatusCode`, `Code` (`invalid_argument`, `not_found`, `in_progress`, `out_of_allowance`, `domain_rejection_limit`, `overloaded`, `disabled`, ...), `Detail`, `Reason`, `RetryAfter` and the raw `Body`.

Two `429` codes mean different things. `out_of_allowance` means the account has no preparations left this month. `domain_rejection_limit` means this domain's preparations failed verification as many times as the monthly limit allows: don't submit this domain again this month, though other domains can still be prepared, and the refused submission cost nothing. Its `Body` also carries `domain`, `rejected`, `limit` and `month`. See the [Extract endpoints docs](https://docs.zenrows.com/extract/endpoints?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk) for every status and failure code.

A `422` with problem code `no_data_extracted` means Extract knows this kind of page but found no data on it. It isn't charged, and the client never retries it, even with `WithMaxRetryCount` set. `response.IsNoDataExtracted()` tells you when you got one. See the [Extract docs](https://docs.zenrows.com/extract/setup?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk).

### Batch

For asynchronous, many-URL scraping jobs, see the separate [Batch API SDK](../batch/README.md) — it's a different service with its own base URL and lifecycle (open/closed jobs, runs, results), so it lives in its own Go module.

### Adaptive Stealth Mode

Set `Mode: scraperapi.ModeAuto` to let Zenrows pick the request configuration for you — it starts with the cheapest viable setup and escalates to `JSRender`/`UsePremiumProxies` only when the target needs it, billing only for the configuration that succeeds.

```go
params := &scraperapi.RequestParameters{Mode: scraperapi.ModeAuto}
response, err := client.Get(context.Background(), "https://httpbin.io/anything", params)
```

### Handling Responses

The `Response` object provides several methods to access details about the HTTP response:

- `Body() []byte`: Returns the raw response body.
- `String() string`: Returns the response body as a string.
- `Status() string`: Returns the status text (e.g., "200 OK").
- `StatusCode() int`: Returns the HTTP status code (e.g., 200).
- `Header() http.Header`: Returns the response headers.
- `Time() time.Duration`: Returns the duration of the request.
- `ReceivedAt() time.Time`: Returns the time when the response was received.
- `Size() int64`: Returns the size of the response in bytes.
- `IsSuccess() bool`: Returns `true` if the response status is in the 2xx range.
- `IsError() bool`: Returns `true` if the response status is 4xx or higher.
- `Problem() *problem.Problem`: Returns a parsed problem description if the response contains an error.
- `Error() error`: Same as `Problem()`, but returns an error type.

In order to access additional details about the scraping process, you can use the following methods:

- `TargetHeaders() http.Header`: Returns headers from the target page.
- `TargetCookies() []*http.Cookie`: Returns cookies set by the target page.

#### Credits in the response body

Every response reports the credits billed for the call in the `X-Request-Credits` header. To get the same number in the body,
for example when a tool between you and Zenrows can only read the body, set `Include` to `IncludeTypeCredits`. A successful
response then comes back as one JSON object, which `CreditsResponse()` decodes:

```go
res, err := client.Get(ctx, "https://httpbin.io/html", &scraperapi.RequestParameters{
    Include: []scraperapi.IncludeType{scraperapi.IncludeTypeCredits},
})
if err != nil {
    log.Fatal(err)
}

wrapped, err := res.CreditsResponse()
if err != nil {
    log.Fatal(err) // scraperapi.ErrNotCreditsResponse for an error response
}
fmt.Println("credits:", wrapped.Credits)

page, err := wrapped.Bytes() // decodes base64 for binary bodies such as screenshots
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(page))
```

`Content` is always the body the same request returns without `Include`, as a string, also when that body is JSON: unmarshal
it yourself. Errors are not wrapped. See [Credits in the response body](https://docs.zenrows.com/fetch/features/include-credits).

### Example

```go
response, err := client.Get(context.Background(), "https://httpbin.io/anything", nil)
if err != nil {
    // handle error
} else {
    if prob := response.Problem(); prob != nil {
        fmt.Println("API Error:", prob.Detail)
        return
    }
    
    fmt.Println("Response Body:", response.String())
    fmt.Println("Response Target Headers:", response.TargetHeaders())
    fmt.Println("Response Target Cookies:", response.TargetCookies())
}
```

### Configuration Options

You can customize the client using different options:

- `WithAPIKey(apiKey string)`: Sets the API key for authentication. If not provided, the SDK will look for
the `ZENROWS_API_KEY` environment variable.
- `WithMaxRetryCount(maxRetryCount int)`: Sets the maximum number of retries of a failed `GET` (see [Retrying](#retrying)). _Default is 0 (no retries)._
- `WithRetryWaitTime(retryWaitTime time.Duration)`: Sets the base of the backoff between retries; 0 means 250ms. _Default is 1 second._
- `WithRetryMaxWaitTime(retryMaxWaitTime time.Duration)`: Sets the maximum backoff wait before a retry. _Default is 30 seconds._
- `WithRetryBudget(retryBudget time.Duration)`: No retry starts after this time from the first attempt. _Default is 90 seconds._
- `WithMaxConcurrentRequests(maxConcurrentRequests int)`: Limits the number of concurrent requests this client sends. _Default is 0 (no limit)._
Make sure this value does not exceed your [plan's concurrency limit](https://docs.zenrows.com/first-steps/pricing?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk#concurrency-support-and-rollover), as it may result in _429 Too Many Requests_ errors.

### Error Handling

The SDK provides custom error types for better error handling:

- `NotConfiguredError`: Thrown when the client is not properly configured (e.g., missing API key).
- `InvalidHTTPMethodError`: Thrown when an unsupported HTTP method is used (e.g., when sending PATCH or DELETE requests).
- `InvalidTargetURLError`: Thrown when an invalid target URL is provided (e.g., target URL is empty, or malformed).
- `InvalidParameterError`: Thrown when invalid parameters are used in the request. See the error message for details.
- `InvalidOptionError`: Returned by every scrape call on a client created with an invalid retry option (for example,
`WithMaxRetryCount(-1)`). No request is sent.
 
### Examples

#### Concurrency

Concurrency in web scraping is essential for efficient data extraction, especially when dealing with multiple URLs.
Managing the number of concurrent requests helps prevent overwhelming the target server and ensures you stay within
rate limits. How many concurrent requests the API accepts depends on [your plan](https://docs.zenrows.com/first-steps/pricing?utm_source=github&utm_medium=readme&utm_campaign=zenrows-go-sdk#concurrency-support-and-rollover).

The SDK does not read your plan's limit, and by default it does not limit concurrency. To set a limit, use the
`WithMaxConcurrentRequests` option when initializing the client: calls above it wait for a running one to finish. The
limit applies to each client separately, so use a single client, or split your plan's limit between clients.

See the [example](examples/concurrency/main.go) below for a demonstration of how to use the SDK with concurrency:

```go
package main

import (
	"context"
	"fmt"
	"sync"

	scraperapi "github.com/zenrows/zenrows-go-sdk/service/api"
)

const (
	maxConcurrentRequests = 5  // run 5 scraping requests at the same time
	totalRequests         = 10 // send a total of 10 scraping requests
)

func main() {
	client := scraperapi.NewClient(
		scraperapi.WithAPIKey("YOUR_API_KEY"),
		scraperapi.WithMaxConcurrentRequests(maxConcurrentRequests),
	)

	var wg sync.WaitGroup
	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			res, err := client.Get(context.Background(), "https://httpbin.io/anything", &scraperapi.RequestParameters{})
			if err != nil {
				fmt.Println(i, err)
				return
			}

			if err = res.Error(); err != nil {
				fmt.Println(i, err)
				return
			}

			fmt.Printf("[#%d]: %s\n", i, res.Status())
		}(i)
	}

	wg.Wait()
	fmt.Println("done")
}
```

This program will output the status of each request, running up to five concurrent requests at a time:

```
[#1]: 200 OK
[#0]: 200 OK
[#9]: 200 OK
[#5]: 200 OK
[#2]: 200 OK
[#8]: 200 OK
[#7]: 200 OK
[#6]: 200 OK
[#4]: 200 OK
[#3]: 200 OK
done
```

#### Retrying

Retries are off by default: the client sends each request once. Set `WithMaxRetryCount` above 0 to turn them on.
The client then retries a `GET` (`Get`, `Fetch`, `Extract`, or `Scrape` with `GET`) when:

1. The API answers `429`, `500`, `502`, `503` or `504`, or a `422` other than Extract's `no_data_extracted`.
2. The connection fails before the request is sent: refused, connect timeout, unreachable network, or a name that
   does not resolve.

It never retries:

1. A `POST` or a `PUT`, or a `GET` whose body is an `io.Reader`. The API does not dedupe a request, even with an
   `Idempotency-Key` header, so a second try could run, and be charged, twice.
2. A reset or an EOF after the request was sent, a read timeout, or a canceled context.
3. A status from the target site: any status when the request sets `ReturnOriginalStatus`, or a status listed in
   `AllowedStatusCodes`.
4. `PrepareDomain` or `PreparedDomainStatus`: their `429` and `503` are answers to read.

Before retry `n` (0 for the first), the client waits the API's `Retry-After` when it is whole seconds, clamped to 250ms
to 30 seconds, even above `WithRetryMaxWaitTime`. Otherwise it waits a random time between 250ms and
`max(250ms, min(RetryMaxWaitTime, RetryWaitTime * 2^n))`. No retry starts after the retry budget (`WithRetryBudget`,
90 seconds from the first attempt). Canceling the context ends the wait at once.

With a count above 0, an invalid retry option makes every scrape call return an `InvalidOptionError`.

**If you already set a retry count:** `502`, `503` and `504` are now retried. A `POST`, a `PUT`, an `io.Reader` body, a
target-site status, and a network error other than a failed connection no longer are. `WithRetryWaitTime` is the
backoff base (1 second by default), not a 5-second minimum. A `Retry-After` now sets the wait, and no retry starts
after 90 seconds. `WithMaxRetryCount(-1)` now returns an `InvalidOptionError` instead of panicking.

See the [example](examples/retries/main.go) below for a demonstration of how to use the SDK with retries:

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	scraperapi "github.com/zenrows/zenrows-go-sdk/service/api"
)

const (
	maxConcurrentRequests = 5  // run 5 scraping requests at the same time
	totalRequests         = 10 // send a total of 10 scraping requests
)

func main() {
	client := scraperapi.NewClient(
		scraperapi.WithAPIKey("YOUR_API_KEY"),
		scraperapi.WithMaxConcurrentRequests(maxConcurrentRequests),
		scraperapi.WithMaxRetryCount(5),                 // retry up to five times
		scraperapi.WithRetryWaitTime(2*time.Second),     // the first retry waits up to 2s, the second up to 4s, and so on
		scraperapi.WithRetryMaxWaitTime(10*time.Second), // but no wait is longer than 10s
	)

	var wg sync.WaitGroup
	for i := 0; i < totalRequests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			now := time.Now() // store the time, to be able to print the elapsed duration

			// target the https://httpbin.io/unstable endpoint, as it fails half of the times, so the retry mechanism takes care of
			// making sure we eventually receive a successful request
			res, err := client.Get(context.Background(), "https://httpbin.io/unstable", &scraperapi.RequestParameters{})
			if err != nil {
				fmt.Println(i, err)
				return
			}

			if err = res.Error(); err != nil {
				fmt.Println(i, err)
				return
			}

			fmt.Printf("[#%d]: %s (in %s)\n", i, res.Status(), time.Since(now))
		}(i)
	}

	wg.Wait()
	fmt.Println("done")
}
```

This program prints the status of each request and its elapsed time. A request that needed retries takes longer, by
the waits described above, so the output looks like this (the times vary from run to run):

```
[#6]: 200 OK (in 743.064708ms)
[#2]: 200 OK (in 1.202448208s)
[#1]: 200 OK (in 1.380041292s)
[#5]: 200 OK (in 1.626613583s)
[#8]: 200 OK (in 2.635505541s)
[#4]: 200 OK (in 3.217849791s)
[#9]: 200 OK (in 3.973982334s) <-- this request retried 1 time
[#3]: 200 OK (in 4.031445708s) <-- this request retried 1 time
[#7]: 200 OK (in 4.130371583s) <-- this request retried 1 time
[#0]: 200 OK (in 8.030251042s) <-- this request retried 2 times
done
```

### Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](../../CONTRIBUTING.md) for details.

## License

This project is licensed under the MIT License - see the [LICENSE](../../LICENSE) file for details.
