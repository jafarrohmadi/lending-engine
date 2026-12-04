package auth

import "testing"

// F-12 (owner decision 2026-12-04): production must not start with demo users that anyone who
// has read the repository can sign in as.
func TestDemoSeeding(t *testing.T) {
	cases := []struct {
		name, env, seed, pass string
		wantSeed, wantErr     bool
	}{
		{"development seeds", "development", "", "", true, false},
		{"development with the default password is fine", "development", "true", "lending123", true, false},
		{"production without seeding", "production", "", "", false, false},
		{"production with seeding off", "production", "false", "lending123", false, false},
		{"production seeding with a secret password", "production", "true", "a-long-random-secret", true, false},
		{"production seeding with no password", "production", "true", "", false, true},
		{"production seeding with the well-known password", "production", "true", "lending123", false, true},
		{"production in any letter case", "PRODUCTION", "TRUE", "lending123", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", tc.env)
			t.Setenv("SEED_DEMO_USERS", tc.seed)
			t.Setenv("DEMO_USER_PASS", tc.pass)
			seed, err := demoSeeding()
			if seed != tc.wantSeed || (err != nil) != tc.wantErr {
				t.Fatalf("got seed=%v err=%v, want seed=%v err=%v", seed, err, tc.wantSeed, tc.wantErr)
			}
		})
	}
}
