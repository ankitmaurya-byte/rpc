// JSON-RPC 2.0 server (stdlib net/rpc + jsonrpc codec).
// Strengths: zero codegen, human-readable wire, works over TCP/HTTP/WebSocket,
//           trivial from any language incl. curl, battle-tested in Ethereum etc.
// Weakness : text payload (bigger/slower than protobuf), no streaming, no schema.
package main

import (
	"errors"
	"io"
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"time"
)

type HelloRequest struct {
	Name  string `json:"name"`
	Count int32  `json:"count"`
}
type HelloReply struct {
	Message  string `json:"message"`
	TsUnixNs int64  `json:"ts_unix_ns"`
}

type Greeter struct{}

func (Greeter) SayHello(r HelloRequest, reply *HelloReply) error {
	if r.Name == "" {
		return errors.New("name required")
	}
	*reply = HelloReply{"hello " + r.Name + " via JSON-RPC", time.Now().UnixNano()}
	return nil
}

func main() {
	srv := rpc.NewServer()
	if err := srv.RegisterName("Greeter", Greeter{}); err != nil {
		log.Fatal(err)
	}
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatal(err)
	}
	log.Println("JSON-RPC listening :50053")
	for {
		conn, err := lis.Accept()
		if err != nil {
			log.Println(err)
			continue
		}
		go func(c io.ReadWriteCloser) { srv.ServeCodec(jsonrpc.NewServerCodec(c)) }(conn)
	}
}
