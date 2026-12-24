package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Site struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type SiteState struct {
	Site
	Checked bool `json:"checked"`
	Up      bool `json:"up"`
	Millis  int  `json:"millis"`
}

// Sites checks every minute whether the websites answer. It only opens their first page.
type Sites struct {
	store *Store
	mutex sync.Mutex
	last  map[string]SiteState
}

func newSites(store *Store) *Sites { return &Sites{store: store, last: map[string]SiteState{}} }

func cleanSites(sites []Site) ([]Site, error) {
	clean := []Site{}
	for _, site := range sites {
		site.Name, site.URL = strings.TrimSpace(site.Name), strings.TrimSpace(site.URL)
		if !strings.Contains(site.URL, "://") {
			site.URL = "https://" + site.URL
		}
		address, err := url.Parse(site.URL)
		if err != nil || address.Host == "" || address.Scheme != "http" && address.Scheme != "https" {
			return nil, errors.New("That isn't a web address")
		}
		if site.Name == "" {
			site.Name = address.Hostname()
		}
		clean = append(clean, site)
	}
	if len(clean) > 30 {
		return nil, errors.New("That's too many")
	}
	return clean, nil
}

func (s *Sites) State() []SiteState {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	states := []SiteState{}
	for _, site := range s.store.Settings().Sites {
		state := s.last[site.URL]
		state.Site = site
		states = append(states, state)
	}
	return states
}

func (s *Sites) Run(ctx context.Context) {
	for {
		s.Check()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}

var siteClient = &http.Client{Timeout: 10 * time.Second}

func (s *Sites) Check() {
	var group sync.WaitGroup
	for _, site := range s.store.Settings().Sites {
		group.Go(func() {
			start := time.Now()
			response, err := siteClient.Get(site.URL)
			state := SiteState{Checked: true, Millis: int(time.Since(start).Milliseconds())}
			if err == nil {
				response.Body.Close()
				state.Up = response.StatusCode < 500
			}
			s.mutex.Lock()
			s.last[site.URL] = state
			s.mutex.Unlock()
		})
	}
	group.Wait()
}
