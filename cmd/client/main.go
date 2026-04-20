// Unified client: exercises all 4 protocols against the 4 demo servers.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/rpc/jsonrpc"
	"time"

	"connectrpc.com/connect"
	pb "github.com/example/rpc-demo/gen/greeter/v1"
	greeterv1connect "github.com/example/rpc-demo/gen/greeter/v1/greeterv1connect"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"storj.io/drpc/drpcconn"
)

func main() {
	name := "ankit"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	callGRPC(ctx, name)
	callDRPC(ctx, name)
	callJSONRPC(name)
	callConnect(ctx, name)
}

func hdr(s string) { fmt.Printf("\n=== %s ===\n", s) }

func callGRPC(ctx context.Context, name string) {
	hdr("gRPC :50051")
	cc, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Println(err)
		return
	}
	defer cc.Close()
	c := pb.NewGreeterClient(cc)
	r, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(r.Message)
	st, err := c.SayHelloStream(ctx, &pb.HelloRequest{Name: name, Count: 3})
	if err != nil {
		log.Println(err)
		return
	}
	for {
		m, err := st.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Println(err)
			return
		}
		fmt.Println("  stream:", m.Message)
	}
}

func callDRPC(ctx context.Context, name string) {
	hdr("dRPC :50052")
	rawConn, err := net.Dial("tcp", "localhost:50052")
	if err != nil {
		log.Println(err)
		return
	}
	conn := drpcconn.New(rawConn)
	defer conn.Close()
	c := pb.NewDRPCGreeterClient(conn)
	r, err := c.SayHello(ctx, &pb.HelloRequest{Name: name})
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(r.Message)
	st, err := c.SayHelloStream(ctx, &pb.HelloRequest{Name: name, Count: 3})
	if err != nil {
		log.Println(err)
		return
	}
	for {
		m, err := st.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Println(err)
			return
		}
		fmt.Println("  stream:", m.Message)
	}
}

func callJSONRPC(name string) {
	hdr("JSON-RPC :50053")
	conn, err := net.Dial("tcp", "localhost:50053")
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()
	c := jsonrpc.NewClient(conn)
	var reply struct {
		Message  string `json:"message"`
		TsUnixNs int64  `json:"ts_unix_ns"`
	}
	if err := c.Call("Greeter.SayHello", map[string]any{"name": name}, &reply); err != nil {
		log.Println(err)
		return
	}
	b, _ := json.Marshal(reply)
	fmt.Println(string(b))
}

func callConnect(ctx context.Context, name string) {
	hdr("Connect :50054")
	c := greeterv1connect.NewGreeterClient(http.DefaultClient, "http://localhost:50054")
	r, err := c.SayHello(ctx, connect.NewRequest(&pb.HelloRequest{Name: name}))
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(r.Msg.Message)
	st, err := c.SayHelloStream(ctx, connect.NewRequest(&pb.HelloRequest{Name: name, Count: 3}))
	if err != nil {
		log.Println(err)
		return
	}
	for st.Receive() {
		fmt.Println("  stream:", st.Msg().Message)
	}
	if err := st.Err(); err != nil {
		log.Println(err)
	}
	_ = st.Close()
}
