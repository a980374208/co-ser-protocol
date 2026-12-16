package meeting

import (
	"context"
	"encoding/json"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

type policyWireServer struct {
	UnimplementedMeetingServiceServer
}

func TestPolicyJSONPresence(t *testing.T) {
	on, off := true, false
	for _, state := range []*bool{nil, &off, &on} {
		for _, msg := range []any{
			&MeetingInfoSetting{E2EeRequired: state},
			&BookMeetingReq{E2EeRequired: state}, &BookMeetingResp{E2EeRequired: state},
			&CreateImmediateMeetingReq{E2EeRequired: state}, &CreateImmediateMeetingResp{E2EeRequired: state},
			&JoinMeetingResp{E2EeRequired: state}, &GetMeetingTokenResp{E2EeRequired: state},
		} {
			data, err := json.Marshal(msg)
			if err != nil {
				t.Fatal(err)
			}
			var fields map[string]any
			if err := json.Unmarshal(data, &fields); err != nil {
				t.Fatal(err)
			}
			value, present := fields["e2eeRequired"]
			if present != (state != nil) || (state != nil && value != *state) {
				t.Fatalf("%T: E2EE JSON presence or value changed", msg)
			}
		}
	}
}

func (policyWireServer) BookMeeting(_ context.Context, req *BookMeetingReq) (*BookMeetingResp, error) {
	return &BookMeetingResp{E2EeRequired: req.E2EeRequired, Detail: &MeetingInfoSetting{E2EeRequired: req.E2EeRequired}}, nil
}
func (policyWireServer) GetMeetings(context.Context, *GetMeetingsReq) (*GetMeetingsResp, error) {
	on, off := true, false
	states := []*bool{nil, &off, &on}
	rows := make([]*MeetingInfoSetting, 4096)
	for i := range rows {
		rows[i] = &MeetingInfoSetting{E2EeRequired: states[i%3]}
	}
	return &GetMeetingsResp{MeetingDetails: rows}, nil
}
func TestPolicyWirePresenceAndLargeCatalog(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	RegisterMeetingServiceServer(server, &policyWireServer{})
	go server.Serve(listener)
	defer server.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithMaxHeaderListSize(4096), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	client := NewMeetingServiceClient(conn)
	on, off := true, false
	states := []*bool{nil, &off, &on}
	check := func(actual, want *bool) {
		t.Helper()
		if (actual == nil) != (want == nil) || (want != nil && *actual != *want) {
			t.Fatal("policy presence or value changed")
		}
	}
	for _, state := range states {
		resp, err := client.BookMeeting(ctx, &BookMeetingReq{E2EeRequired: state})
		if err != nil {
			t.Fatal(err)
		}
		check(resp.E2EeRequired, state)
		check(resp.Detail.E2EeRequired, state)
	}
	var headers metadata.MD
	resp, err := client.GetMeetings(ctx, &GetMeetingsReq{}, grpc.Header(&headers))
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.MeetingDetails) != 4096 || len(headers.Get("cohavora-meetings-e2ee")) != 0 {
		t.Fatal("unexpected catalog or policy header")
	}
	for i, row := range resp.MeetingDetails {
		check(row.E2EeRequired, states[i%3])
	}
}
