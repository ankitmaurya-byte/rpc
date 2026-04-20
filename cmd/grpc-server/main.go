// gRPC server: HTTP/2 + protobuf framing. Google's flagship RPC.
// Strengths: huge ecosystem, multi-language, streaming, deadlines, interceptors.
// Weakness : HTTP/2 only (no browser without grpc-web), heavier runtime.
package main

import (
	"context"
	"log"
	"net"
	"time"

	pb "github.com/example/rpc-demo/gen/greeter/v1"
	"google.golang.org/grpc"
)

type server struct{ pb.UnimplementedGreeterServer }

func (s *server) SayHello(_ context.Context, r *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "hello " + r.Name + " via gRPC", TsUnixNs: time.Now().UnixNano()}, nil
}

func (s *server) SayHelloStream(r *pb.HelloRequest, stream pb.Greeter_SayHelloStreamServer) error {
	n := int(r.Count)
	if n <= 0 {
		n = 3
	}
	for i := 0; i < n; i++ {
		if err := stream.Send(&pb.HelloReply{
			Message:  "stream msg " + r.Name,
			TsUnixNs: time.Now().UnixNano(),
		}); err != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterGreeterServer(s, &server{})
	log.Println("gRPC listening :50051")
	log.Fatal(s.Serve(lis))
}
