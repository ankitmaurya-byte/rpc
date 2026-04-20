// ConnectRPC server (connectrpc.com/connect): HTTP/1.1+2, protobuf OR JSON.
// Strengths: browser-friendly (no grpc-web proxy), works with curl, same schema
//           as gRPC, supports gRPC + gRPC-Web + Connect protocols on one port.
// Weakness : Go/TS/Swift/Kotlin/Python only; slightly higher overhead than raw gRPC.
package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"connectrpc.com/connect"
	pb "github.com/example/rpc-demo/gen/greeter/v1"
	greeterv1connect "github.com/example/rpc-demo/gen/greeter/v1/greeterv1connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

type server struct{}

func (server) SayHello(_ context.Context, req *connect.Request[pb.HelloRequest]) (*connect.Response[pb.HelloReply], error) {
	return connect.NewResponse(&pb.HelloReply{
		Message: "hello " + req.Msg.Name + " via Connect", TsUnixNs: time.Now().UnixNano(),
	}), nil
}

func (server) SayHelloStream(_ context.Context, req *connect.Request[pb.HelloRequest], stream *connect.ServerStream[pb.HelloReply]) error {
	n := int(req.Msg.Count)
	if n <= 0 {
		n = 3
	}
	for i := 0; i < n; i++ {
		if err := stream.Send(&pb.HelloReply{
			Message: "stream msg " + req.Msg.Name, TsUnixNs: time.Now().UnixNano(),
		}); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func main() {
	mux := http.NewServeMux()
	path, handler := greeterv1connect.NewGreeterHandler(server{})
	mux.Handle(path, handler)
	log.Println("Connect listening :50054")
	log.Fatal(http.ListenAndServe(":50054", h2c.NewHandler(mux, &http2.Server{})))
}
