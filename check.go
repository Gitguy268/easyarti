package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

func checkTor(addr string) error {
	// Use a fixed SOCKS proxy even if the environment sets NO_PROXY=*.
	client := http.Client{
		Timeout: 45 * time.Second,
		Transport: &http.Transport{
			Proxy:             http.ProxyURL(&url.URL{Scheme: "socks5h", Host: addr}),
			DisableKeepAlives: true,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get("https://check.torproject.org/api/ip")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("check service returned HTTP %d", resp.StatusCode)
	}
	return verdict(resp.Body)
}

func verdict(body io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(body, 4097))
	if err != nil {
		return err
	}
	var result struct{ IsTor *bool }
	if len(data) > 4096 || json.Unmarshal(data, &result) != nil || result.IsTor == nil {
		return errors.New("unexpected check service response")
	}
	if !*result.IsTor {
		return errors.New("check service reported a non-Tor connection")
	}
	return nil
}
