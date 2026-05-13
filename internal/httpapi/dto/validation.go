package dto

import (
	"net"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var (
	registerOnce       sync.Once
	lineFieldPattern   = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	displayHostPattern = regexp.MustCompile(`^(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)(?:\.(?i:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?))*$`)
)

func RegisterValidations() error {
	var registerErr error
	registerOnce.Do(func() {
		engine, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}

		if err := engine.RegisterValidation("linefield", validateLineField); err != nil {
			registerErr = err
			return
		}
		if err := engine.RegisterValidation("displayaddr", validateDisplayAddress); err != nil {
			registerErr = err
			return
		}
		if err := engine.RegisterValidation("httpurl", validateHTTPURL); err != nil {
			registerErr = err
			return
		}
	})

	return registerErr
}

func validateLineField(fl validator.FieldLevel) bool {
	return lineFieldPattern.MatchString(fl.Field().String())
}

func validateDisplayAddress(fl validator.FieldLevel) bool {
	value := strings.TrimSpace(fl.Field().String())
	if value == "" {
		return false
	}
	if net.ParseIP(value) != nil {
		return true
	}
	return displayHostPattern.MatchString(value)
}

func validateHTTPURL(fl validator.FieldLevel) bool {
	value := strings.TrimSpace(fl.Field().String())
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if parsed.Host == "" {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
