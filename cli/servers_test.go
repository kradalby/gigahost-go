package cli

import (
	"bytes"
	"net/http"
	"testing"

	gigahost "github.com/kradalby/gigahost-go/client"
	"github.com/kradalby/gigahost-go/client/testhelper"
)

// Shapes the live powerstate endpoint sends: on, off and unknown.
const (
	stateOff     = `{"meta":{"status":200,"powerstate":false,"timestamp":1796229987},"data":[]}`
	stateOn      = `{"meta":{"status":200,"powerstate":true,"timestamp":1796229987},"data":[]}`
	stateUnknown = `{"meta":{"status":200,"powerstate":-1,"timestamp":1796229987},"data":[]}`
	rejected     = `{"meta":{"status":405,"status_message":"405 Method Not Allowed"}}`
)

// Reboot boots an off server, but must never fire on one that is running or
// whose state the API cannot tell.
func TestPowerOn(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		powerOn    int
		state      string // "" means no powerstate request is expected
		wantReboot bool
		wantErr    bool
	}{
		{name: "api accepts", powerOn: http.StatusOK},
		{name: "rejected, off", powerOn: http.StatusMethodNotAllowed, state: stateOff, wantReboot: true},
		{name: "rejected, on", powerOn: http.StatusMethodNotAllowed, state: stateOn, wantErr: true},
		{name: "rejected, unknown", powerOn: http.StatusBadRequest, state: stateUnknown, wantErr: true},
		{name: "other error", powerOn: http.StatusForbidden, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := testhelper.NewServer(t)

			on := srv.Expect(http.MethodGet, "/servers/1/power/on")
			if tc.powerOn != http.StatusOK {
				on.Respond(tc.powerOn, rejected)
			}

			if tc.state != "" {
				srv.Expect(http.MethodGet, "/servers/1/powerstate").Respond(http.StatusOK, tc.state)
			}

			if tc.wantReboot {
				srv.Expect(http.MethodGet, "/servers/1/reboot")
			}

			cl, err := gigahost.NewClient(
				gigahost.WithBaseURL(srv.URL()),
				gigahost.WithHTTPClient(srv.Client()),
				gigahost.WithToken("t"),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			var out bytes.Buffer

			err = powerOn(t.Context(), &Context{Out: &out, Err: &out}, cl, "1")
			if gotErr := err != nil; gotErr != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
