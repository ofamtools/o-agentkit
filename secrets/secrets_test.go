package secrets

import "testing"

func TestHideLikelySecretsDoesNotDoubleRedact(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "known anthropic key after token label",
			in:   "token: sk-ant-api03-abcdefghijklmnopqrstuvwxyz012345",
			want: "token: [hidden: an Anthropic key]",
		},
		{
			name: "idempotent on already redacted marker",
			in:   "token: [hidden: an Anthropic key] and api_key=[hidden]",
			want: "token: [hidden: an Anthropic key] and api_key=[hidden]",
		},
		{
			name: "known key plus separate likely secret",
			in:   "token: sk-ant-api03-abcdefghijklmnopqrstuvwxyz012345 password=supersecretvalue",
			want: "token: [hidden: an Anthropic key] [hidden]",
		},
		{
			name: "non-marker bracketed secret still redacted",
			in:   "token: [hidden_real_secret_value_12345",
			want: "[hidden]",
		},
		{
			name: "url credentials before marker still redacted",
			in:   "https://alice:topsecret@example.com/[hidden]",
			want: "https[hidden]example.com/[hidden]",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HideLikelySecrets(tc.in); got != tc.want {
				t.Fatalf("HideLikelySecrets(%q) = %q, want %q", tc.in, got, tc.want)
			}
			// Must also be idempotent on a second pass.
			if again := HideLikelySecrets(tc.want); again != tc.want {
				t.Fatalf("second HideLikelySecrets(%q) = %q, want %q", tc.want, again, tc.want)
			}
		})
	}
}
