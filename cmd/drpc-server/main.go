// dRPC server (storj.io/drpc): lightweight gRPC alternative.
// Strengths: no HTTP/2 overhead (plain TCP framing), ~5x smaller, fewer allocs,
//           same proto schema as gRPC, great for internal service-to-service.
// Weakness : smaller ecosystem, no browser/grpc-web, only Go/Rust impls.
package main

import (
	"context"
	"log"
	"net"
	"time"

	pb "github.com/example/rpc-demo/gen/greeter/v1"
	"storj.io/drpc/drpcmux"
	"storj.io/drpc/drpcserver"
)

type server struct{}

func (server) SayHello(_ context.Context, r *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "hello " + r.Name + " via dRPC", TsUnixNs: time.Now().UnixNano()}, nil
}

func (server) SayHelloStream(r *pb.HelloRequest, stream pb.DRPCGreeter_SayHelloStreamStream) error {
	n := int(r.Count)
	if n <= 0 {
		n = 3
	}
	for i := 0; i < n; i++ {
		if err := stream.Send(&pb.HelloReply{
			Message: "stream msg " + r.Name, TsUnixNs: time.Now().UnixNano(),
		}); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal(err)
	}
	mux := drpcmux.New()
	if err := pb.DRPCRegisterGreeter(mux, server{}); err != nil {
		log.Fatal(err)
	}
	log.Println("dRPC listening :50052")
	log.Fatal(drpcserver.New(mux).Serve(context.Background(), lis))
}
