package main

import (
	"context"
	"log"
	"net"
	"sort"

	core "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	auth "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	"google.golang.org/grpc"
)

type authServer struct {
	auth.UnimplementedAuthorizationServer
}

func (s *authServer) Check(ctx context.Context, req *auth.CheckRequest) (*auth.CheckResponse, error) {
	logIncomingHTTP(req)

	// OkHttpResponse: use append_action only (deprecated `append` must stay unset so Envoy
	// uses the switch in ext_authz_grpc_impl.cc).
	//
	// Envoy maps actions to buckets that are applied in encodeHeaders in this order:
	//   1) APPEND_IF_EXISTS_OR_ADD  -> addCopy
	//   2) OVERWRITE_IF_EXISTS_OR_ADD -> setCopy  (replaces ALL values for that key)
	//   3) ADD_IF_ABSENT -> addCopy if missing
	//   4) OVERWRITE_IF_EXISTS -> setCopy if key exists
	// Because (1) runs before (2), pairing APPEND then OVERWRITE_IF_EXISTS_OR_ADD for the
	// same header makes setCopy drop the appended value — only the overwrite survives.
	//
	// To emit two response lines with the same name (custom / non-O(1) header), use two
	// APPEND_IF_EXISTS_OR_ADD entries; upstream may still contribute its own value first.
	demo := "x-demo-collide"
	resp := &auth.CheckResponse{
		HttpResponse: &auth.CheckResponse_OkResponse{
			OkResponse: &auth.OkHttpResponse{
				Headers: []*core.HeaderValueOption{
					{
						Header:       &core.HeaderValue{Key: "x-extauthz-request", Value: "injected-for-upstream"},
						AppendAction: core.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD,
					},
				},
				ResponseHeadersToAdd: []*core.HeaderValueOption{
					{
						Header:       &core.HeaderValue{Key: demo, Value: "from-extauthz-first"},
						AppendAction: core.HeaderValueOption_OVERWRITE_IF_EXISTS_OR_ADD,
					},
					{
						Header:       &core.HeaderValue{Key: demo, Value: "from-extauthz-second"},
						AppendAction: core.HeaderValueOption_APPEND_IF_EXISTS_OR_ADD,
					},
				},
			},
		},
	}
	logOutgoingCheckResponse(resp)
	return resp, nil
}

func logIncomingHTTP(req *auth.CheckRequest) {
	http := req.GetAttributes().GetRequest().GetHttp()
	if http == nil {
		log.Print("Check: (no attributes.request.http)")
		return
	}
	log.Printf("Check: %s %s %s", http.GetMethod(), http.GetPath(), http.GetHost())
	h := http.GetHeaders()
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		log.Printf("  <- %s: %s", k, h[k])
	}
}

func logOutgoingCheckResponse(resp *auth.CheckResponse) {
	switch r := resp.GetHttpResponse().(type) {
	case *auth.CheckResponse_OkResponse:
		ok := r.OkResponse
		log.Print("CheckResponse: ok_response")
		for _, opt := range ok.GetHeaders() {
			log.Print(formatHeaderOption("  -> request", opt))
		}
		for _, opt := range ok.GetResponseHeadersToAdd() {
			log.Print(formatHeaderOption("  -> response", opt))
		}
	case *auth.CheckResponse_DeniedResponse:
		log.Print("CheckResponse: denied_response")
	default:
		log.Print("CheckResponse: (empty http_response oneof)")
	}
}

func formatHeaderOption(prefix string, opt *core.HeaderValueOption) string {
	h := opt.GetHeader()
	return prefix + " " + h.GetKey() + ": " + h.GetValue() +
		"  append_action=" + opt.GetAppendAction().String()
}

func main() {
	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	s := grpc.NewServer()
	auth.RegisterAuthorizationServer(s, &authServer{})
	log.Printf("ext_authz gRPC listening on %s", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
