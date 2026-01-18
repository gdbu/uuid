package uuid

import (
	"encoding/json"
	"strings"
	"testing"
)

var (
	uuidSink   UUID
	stringSink string
)

func TestUUID_JSONRoundTrip(t *testing.T) {
	t.Parallel()

	var (
		ts  testStruct
		nts testStruct
		bs  []byte
		err error
	)

	ts.UUID = makeUUID(6)

	// marshal
	if bs, err = json.Marshal(ts); err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// unmarshal
	if err = json.Unmarshal(bs, &nts); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// compare
	if ts != nts {
		t.Fatalf("round trip mismatch: expected %+v, got %+v", ts, nts)
	}
}

func TestUUID_StringFormats(t *testing.T) {
	t.Parallel()

	id := makeUUID(6)

	const (
		expectedSuffix         = "-0600-00000000"
		expectedExtendedSuffix = "-0600-000000000000"
	)

	// Derive the random prefix based on the standard format suffix.
	parts := strings.Split(id.String(), expectedSuffix)
	if len(parts) != 2 {
		t.Fatalf("unexpected UUID string format: %q (expected it to contain suffix %q exactly once)", id.String(), expectedSuffix)
	}
	randomPrefix := parts[0]

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "standard UUID format",
			got:  id.String(),
			want: randomPrefix + expectedSuffix,
		},
		{
			name: "extended (microsoft) UUID format",
			got:  id.ExtendedString(),
			want: randomPrefix + expectedExtendedSuffix,
		},
	}

	for _, tt := range tests {
		tt := tt // capture
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.got != tt.want {
				t.Fatalf("mismatch:\n  got:  %q\n  want: %q", tt.got, tt.want)
			}
		})
	}
}

func TestUUID_IsZero(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   UUID
		want bool
	}{
		{
			name: "zero value is zero",
			id:   UUID{},
			want: true,
		},
		{
			name: "Make() is non-zero",
			id:   Make(),
			want: false,
		},
	}

	for _, tt := range tests {
		tt := tt // capture
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.id.IsZero(); got != tt.want {
				t.Fatalf("IsZero() mismatch: got %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkUUID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		uuidSink = Make()
	}
	b.ReportAllocs()
}

func BenchmarkUUIDParallel(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			uuidSink = Make()
		}
	})
	b.ReportAllocs()
}

func BenchmarkUUIDString(b *testing.B) {
	u := New()
	for i := 0; i < b.N; i++ {
		stringSink = u.String()
	}
	b.ReportAllocs()
}

// testStruct is used to simulate a struct including a UUID
type testStruct struct {
	UUID UUID `json:"uuid"`
}
