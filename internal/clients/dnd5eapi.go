package clients

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const baseURL = "https://www.dnd5eapi.co/api/2014"

var ErrNotFound = errors.New("not found")

type DnD5eAPI struct {
	url string
}

func NewDnD5eAPIClient() *DnD5eAPI {
	return &DnD5eAPI{
		url: baseURL,
	}
}

func (c *DnD5eAPI) GetMonster(ctx context.Context, name string) (*Monster, error) {
	monsterURL, err := url.Parse(c.url + "/monsters/" + url.PathEscape(name))
	if err != nil {
		return nil, fmt.Errorf("creating monsters URL: %w", err)
	}

	var monster Monster
	if err := c.get(ctx, monsterURL.String(), &monster); err != nil {
		return nil, err
	}

	return &monster, nil
}

func (c *DnD5eAPI) GetSpell(ctx context.Context, name string) (*Spell, error) {
	spellsURL, err := url.Parse(c.url + "/spells/" + url.PathEscape(name))
	if err != nil {
		return nil, fmt.Errorf("creating spells URL: %w", err)
	}

	var spell Spell
	if err := c.get(ctx, spellsURL.String(), &spell); err != nil {
		return nil, err
	}

	return &spell, nil
}

func (c *DnD5eAPI) get(ctx context.Context, requestURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("performing http call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code %d from %s", resp.StatusCode, requestURL)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decoding response body: %w", err)
	}

	return nil
}
