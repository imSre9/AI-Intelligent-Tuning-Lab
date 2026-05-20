package common

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type Requester struct {
	URL    string
	Method string
	Body   interface{}
	client *http.Client
	bytes  []byte
}

// Protocol  ...
const Protocol = "http"

// StatusOk ...
const StatusOk = 200

func RemoteCall(req Requester, dest interface{}) error {
	r := &req
	err := r.newClient()
	if err != nil {
		return err
	}

	Debugf("", "%v request\n\t%s\n", req.URL, req.bytes)

	response, err := r.execute()
	if err != nil {
		return err
	}

	if response.Body == nil {
		return fmt.Errorf("response is nil")
	}

	defer response.Body.Close()

	bytesData, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	Debugf("", "%v response\n\t%s\n", req.URL, bytesData)

	if response.StatusCode != StatusOk {
		return fmt.Errorf("%s", parseMessage(bytesData))
	}

	if len(bytesData) == 0 {
		return nil
	}

	return json.Unmarshal(bytesData, dest)
}

func (r *Requester) newClient() error {
	url := Protocol + "://" + r.URL
	timeout := time.Duration(5) * time.Minute

	r.URL = url
	r.Method = strings.ToUpper(r.Method)

	var client = &http.Client{
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout: 900 * time.Millisecond, // conn timeout
			}).DialContext,
			DisableKeepAlives:     true,
			ResponseHeaderTimeout: timeout,
		},
	}

	r.client = client

	if r.Body == nil && r.Method == "GET" {
		r.bytes = nil
		return nil
	}

	// Avoid escaping special characters such as "<" and ">"
	bf := bytes.NewBuffer([]byte{})
	jsonEncoder := json.NewEncoder(bf)
	jsonEncoder.SetEscapeHTML(false)
	err := jsonEncoder.Encode(r.Body)

	if err != nil {
		return fmt.Errorf("json Encode  %v err: %v", r.Body, err)
	}

	r.bytes = bf.Bytes()

	return nil
}

func (r *Requester) execute() (*http.Response, error) {
	request, err := http.NewRequest(r.Method, r.URL, bytes.NewReader(r.bytes))
	if err != nil {
		return nil, err
	}

	if r.bytes != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := r.client.Do(request)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func parseMessage(resp []byte) string {
	var response struct {
		Success bool        `json:"suc"`
		Message interface{} `json:"msg"`
	}

	if err := json.Unmarshal(resp, &response); err != nil {
		return string(resp)
	}

	if !response.Success {
		return fmt.Sprint(response.Message)
	}

	return ""
}
