package clients

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetMonster(t *testing.T) {
	tests := map[string]struct {
		name          string
		handler       http.HandlerFunc
		canceledCtx   bool
		wantErr       error
		wantMonster   *Monster
		wantErrNotNil bool
	}{
		"success": {
			name: "goblin",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/monsters/goblin" {
					http.Error(w, "unexpected path", http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"index":"goblin","name":"Goblin","hit_points":7}`))
			},
			wantMonster: &Monster{Index: "goblin", Name: "Goblin", HitPoints: 7},
		},
		"not found": {
			name: "not-a-monster",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr: ErrNotFound,
		},
		"unexpected status code": {
			name: "goblin",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantErrNotNil: true,
		},
		"canceled context": {
			name: "goblin",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte(`{"index":"goblin"}`))
			},
			canceledCtx:   true,
			wantErrNotNil: true,
		},
	}

	for testName, tc := range tests {
		t.Run(testName, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()

			client := &DnD5eAPI{url: server.URL}

			ctx := context.Background()
			if tc.canceledCtx {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			}

			monster, err := client.GetMonster(ctx, tc.name)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if tc.wantErrNotNil {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if monster.Name != tc.wantMonster.Name || monster.HitPoints != tc.wantMonster.HitPoints {
				t.Errorf("unexpected monster: %+v", monster)
			}
		})
	}
}

func TestGetSpell(t *testing.T) {
	tests := map[string]struct {
		name        string
		handler     http.HandlerFunc
		wantErr     error
		wantSpell   *Spell
		wantErrOnly bool
	}{
		"success": {
			name: "fireball",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/spells/fireball" {
					http.Error(w, "unexpected path", http.StatusBadRequest)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"index":"fireball","name":"Fireball","level":3}`))
			},
			wantSpell: &Spell{Index: "fireball", Name: "Fireball", Level: 3},
		},
		"not found": {
			name: "not-a-spell",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
			},
			wantErr: ErrNotFound,
		},
	}

	for testName, tc := range tests {
		t.Run(testName, func(t *testing.T) {
			server := httptest.NewServer(tc.handler)
			defer server.Close()

			client := &DnD5eAPI{url: server.URL}

			spell, err := client.GetSpell(context.Background(), tc.name)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if spell.Name != tc.wantSpell.Name || spell.Level != tc.wantSpell.Level {
				t.Errorf("unexpected spell: %+v", spell)
			}
		})
	}
}
