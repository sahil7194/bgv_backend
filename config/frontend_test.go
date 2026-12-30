package config

import (
	"reflect"
	"testing"
)

func TestLoadFrontendMultipleURLs(t *testing.T) {
	t.Setenv("CLIENT_DASHBOARD_URL", ` https://portal.acme.com/ , "https://Portal-Acme.vercel.app", https://portal.acme.com/login,,`)
	f := loadFrontend("CLIENT_DASHBOARD_URL", "http://localhost:4300")
	if f.URL != "https://portal.acme.com" {
		t.Errorf("URL = %q", f.URL)
	}
	want := []string{"https://portal.acme.com", "https://portal-acme.vercel.app"}
	if !reflect.DeepEqual(f.Origins, want) {
		t.Errorf("Origins = %q, want %q", f.Origins, want)
	}
}

func TestLoadFrontendFallbacks(t *testing.T) {
	f := loadFrontend("INVITE_FORM_URL", "http://localhost:4200", "FORM_BASE_URL")
	if f.URL != "http://localhost:4200" || !reflect.DeepEqual(f.Origins, []string{"http://localhost:4200"}) {
		t.Errorf("default: %+v", f)
	}

	t.Setenv("FORM_BASE_URL", "https://form.acme.com/")
	f = loadFrontend("INVITE_FORM_URL", "http://localhost:4200", "FORM_BASE_URL")
	if f.URL != "https://form.acme.com" {
		t.Errorf("legacy: %+v", f)
	}

	t.Setenv("INVITE_FORM_URL", "https://verify.acme.com")
	f = loadFrontend("INVITE_FORM_URL", "http://localhost:4200", "FORM_BASE_URL")
	if f.URL != "https://verify.acme.com" {
		t.Errorf("new name should win: %+v", f)
	}
}
