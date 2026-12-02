package client

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"net/url"
	"time"
)

// PowerState is the response from /servers/{id}/powerstate.
//
// The live API puts `powerstate` and `timestamp` in `meta` with an empty
// `data`; older responses had them at the top level, so both are read.
// The value is true/false, or -1 when the API cannot tell.
type PowerState struct {
	PowerState bool
	// Known is false when the API reported the state as unknown (-1).
	Known     bool
	Timestamp time.Time
}

// UnmarshalJSON handles both payload placements and the mixed-type value.
func (p *PowerState) UnmarshalJSON(data []byte) error {
	type fields struct {
		PowerState jsontext.Value `json:"powerstate"`
		Timestamp  apiUnixTime    `json:"timestamp"`
	}

	var r struct {
		fields

		Meta fields `json:"meta"`
	}
	if err := unmarshalJSON(data, &r); err != nil {
		return err
	}

	f := r.fields
	if len(f.PowerState) == 0 {
		f = r.Meta
	}

	*p = PowerState{Timestamp: time.Time(f.Timestamp)}

	if len(f.PowerState) == 0 {
		return errors.New("gigahost: powerstate missing from response")
	}

	var on apiBool
	if err := unmarshalJSON(f.PowerState, &on); err != nil {
		// -1 (or any other value) means the API does not know.
		return nil //nolint:nilerr
	}

	p.PowerState, p.Known = bool(on), true

	return nil
}

// GetPowerState returns whether the server is powered on.
func (s *ServersService) GetPowerState(ctx context.Context, serverID string) (*PowerState, error) {
	if serverID == "" {
		return nil, errors.New("gigahost: GetPowerState: serverID is empty")
	}

	var out PowerState
	if _, err := s.client.do(ctx, requestOptions{
		method:     "GET",
		path:       "/servers/" + url.PathEscape(serverID) + "/powerstate",
		dst:        &out,
		noEnvelope: true,
	}); err != nil {
		return nil, err
	}

	return &out, nil
}

// Reboot triggers a reboot of the server.
func (s *ServersService) Reboot(ctx context.Context, serverID string) error {
	if serverID == "" {
		return errors.New("gigahost: Reboot: serverID is empty")
	}

	_, err := s.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/servers/" + url.PathEscape(serverID) + "/reboot",
	})

	return err
}

// PowerOn turns the server on.
func (s *ServersService) PowerOn(ctx context.Context, serverID string) error {
	if serverID == "" {
		return errors.New("gigahost: PowerOn: serverID is empty")
	}

	_, err := s.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/servers/" + url.PathEscape(serverID) + "/power/on",
	})

	return err
}

// PowerOff turns the server off.
func (s *ServersService) PowerOff(ctx context.Context, serverID string) error {
	if serverID == "" {
		return errors.New("gigahost: PowerOff: serverID is empty")
	}

	_, err := s.client.do(ctx, requestOptions{
		method: "GET",
		path:   "/servers/" + url.PathEscape(serverID) + "/power/off",
	})

	return err
}
