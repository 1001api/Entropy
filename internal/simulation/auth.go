package simulation

import (
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"entropy/internal/config"
)

func AuthDecision(registered, loggedIn, refreshable bool, wanted string) string {
	if loggedIn {
		return wanted
	}
	if refreshable {
		return "refresh"
	}
	if registered {
		return "login"
	}
	return "register"
}

func (u *User) expire(now time.Time) {
	if !u.Expires.IsZero() && !u.Expires.After(now) {
		u.Token = ""
	}
	u.Cookies = slices.DeleteFunc(u.Cookies, func(c *http.Cookie) bool { return !c.Expires.IsZero() && !c.Expires.After(now) })
}

func (u *User) onboard(c *config.Config, wanted string) string {
	u.Reason = "Left during authentication"
	if u.Origin != origin(c) {
		return "leave"
	}
	_, refresh := c.Auth["refresh"]
	next := AuthDecision(u.Registered, u.Token != "" || len(u.Cookies) > 0, refresh && u.Refresh != "", wanted)
	if next != wanted {
		if _, ok := c.Auth[next]; !ok || u.Blocked[next] || u.Pending == "" && u.rng().Float64() < .2*(1-u.trait("engagement")) {
			return "leave"
		}
		u.Pending = wanted
	}
	u.Reason = "Between actions"
	return next
}

func (u *User) authorize(r *http.Request, name string) {
	if u.Token != "" {
		r.Header.Set("Authorization", "Bearer "+u.Token)
	}
	if name == "refresh" {
		r.Header.Set("Authorization", "Bearer "+u.Refresh)
	}
	if len(u.Cookies) == 0 {
		return
	}
	jar, _ := cookiejar.New(nil)
	jar.SetCookies(r.URL, u.Cookies)
	for _, cookie := range jar.Cookies(r.URL) {
		r.AddCookie(cookie)
	}
}

func (u *User) rememberCookies(target *url.URL, cookies []*http.Cookie) {
	for _, c := range cookies {
		if c.Domain != "" && !strings.EqualFold(strings.TrimPrefix(c.Domain, "."), target.Hostname()) {
			continue
		}
		if !strings.HasPrefix(c.Path, "/") {
			c.Path = path.Dir(target.Path)
		}
		u.Cookies = slices.DeleteFunc(u.Cookies, func(old *http.Cookie) bool { return old.Name == c.Name && old.Path == c.Path })
		if c.MaxAge < 0 {
			continue
		}
		if c.MaxAge > 0 {
			c.Expires = time.Now().Add(time.Duration(c.MaxAge) * time.Second)
			c.MaxAge = 0
		}
		u.Cookies = append(u.Cookies, c)
	}
	u.expire(time.Now())
}

func (u *User) updateAuth(a config.Action, name string, result Result, data map[string]any, resp *http.Response) {
	if name == "refresh" && !result.Success {
		u.Refresh = ""
	}
	if result.Status == 401 {
		u.Token, u.Cookies = "", nil
		if a.Auth {
			u.Pending = name
		}
	}
	if !result.Success {
		if name == "login" || name == "register" {
			u.Pending = ""
		}
		return
	}
	u.rememberCookies(resp.Request.URL, resp.Cookies())
	if name != "register" && name != "login" && name != "refresh" {
		return
	}
	u.Registered = true
	token, _ := data["token"].(string)
	if token == "" {
		token, _ = data["access_token"].(string)
	}
	if token != "" {
		u.Token, u.Expires = token, time.Time{}
		if n, ok := data["expires_in"].(json.Number); ok {
			seconds, _ := n.Float64()
			u.Expires = time.Now().Add(time.Duration(seconds * float64(time.Second)))
		}
	}
	if refresh, ok := data["refresh_token"].(string); ok {
		u.Refresh = refresh
	}
	if name != "register" && token == "" && len(u.Cookies) == 0 {
		u.Refresh = ""
		u.Pending = ""
	}
}
