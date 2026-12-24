package updater

import (
	"context"
	"io"
	"net/http"
	"time"
)

const minimumBodyRate = 1 << 20 // one mebibyte per second

type timeoutRoundTripper struct {
	base          http.RoundTripper
	headerTimeout time.Duration
	bodyTimeout   time.Duration
}

func (t *timeoutRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancel(request.Context())
	headerTimer := time.AfterFunc(t.headerTimeout, cancel)
	response, err := t.base.RoundTrip(request.WithContext(ctx))
	headerTimer.Stop()
	if err != nil {
		cancel()
		return nil, err
	}
	if response.Body == nil {
		cancel()
		return response, nil
	}

	readTimeout := scaledBodyTimeout(t.bodyTimeout, response.ContentLength)
	bodyTimer := time.AfterFunc(readTimeout, cancel)
	response.Body = &timeoutReadCloser{
		ReadCloser:   response.Body,
		timer:        bodyTimer,
		cancel:       cancel,
		resetOnRead:  response.ContentLength < 0,
		resetTimeout: t.bodyTimeout,
	}
	return response, nil
}

type timeoutReadCloser struct {
	io.ReadCloser
	timer        *time.Timer
	cancel       context.CancelFunc
	resetOnRead  bool
	resetTimeout time.Duration
}

func (body *timeoutReadCloser) Read(data []byte) (int, error) {
	count, err := body.ReadCloser.Read(data)
	if body.resetOnRead && count > 0 {
		body.timer.Reset(body.resetTimeout)
	}
	return count, err
}

func (body *timeoutReadCloser) Close() error {
	body.timer.Stop()
	body.cancel()
	return body.ReadCloser.Close()
}

func scaledBodyTimeout(base time.Duration, contentLength int64) time.Duration {
	if contentLength <= 0 {
		return base
	}
	mebibytes := contentLength / minimumBodyRate
	if contentLength%minimumBodyRate != 0 {
		mebibytes++
	}
	if mebibytes > int64((1<<63-1)/int64(time.Second)) {
		return time.Duration(1<<63 - 1)
	}
	extra := time.Duration(mebibytes) * time.Second
	if base > time.Duration(1<<63-1)-extra {
		return time.Duration(1<<63 - 1)
	}
	return base + extra
}
