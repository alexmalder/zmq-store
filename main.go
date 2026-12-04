// Hello server
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/alexflint/go-arg"
	zmq "github.com/go-zeromq/zmq4"
	"github.com/vmihailenco/msgpack/v5"
)

type Item struct {
	Foo string
}

func ExampleMarshal(item Item) ([]byte, error) {
	b, err := msgpack.Marshal(item)
	if err != nil {
		log.Fatal(err)
	}
	return b, err
}

func ExampleUnmarshal(b []byte) (Item, error) {
	var item Item
	err := msgpack.Unmarshal(b, &item)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(item.Foo)
	return item, err
}

func hwclient(item Item) error {
	ctx := context.Background()
	socket := zmq.NewReq(ctx, zmq.WithDialerRetry(time.Second))
	defer socket.Close()

	fmt.Printf("Connecting to hello world server...")
	if err := socket.Dial("tcp://localhost:5555"); err != nil {
		return fmt.Errorf("dialing: %w", err)
	}

	b, err := ExampleMarshal(item)
	if err != nil {
		log.Fatal(err)
	}

	m := zmq.NewMsg(b)
	fmt.Println("sending ", m)
	if err := socket.Send(m); err != nil {
		return fmt.Errorf("sending: %w", err)
	}

	// Wait for reply.
	r, err := socket.Recv()
	if err != nil {
		return fmt.Errorf("receiving: %w", err)
	}
	fmt.Println("received ", r.String())
	return nil
}

func hwserver() error {
	port := 5555
	ctx := context.Background()
	// Socket to talk to clients
	socket := zmq.NewRep(ctx)
	defer socket.Close()
	if err := socket.Listen(fmt.Sprintf("tcp://*:%d", port)); err != nil {
		return fmt.Errorf("listening: %w", err)
	}

	log.Printf("0mq server listening on port %d", port)

	for {
		msg, err := socket.Recv()
		if err != nil {
			return fmt.Errorf("receiving: %w", err)
		}
		fmt.Println("Received ", msg)

		item, err := ExampleUnmarshal(msg.Bytes())
		if err != nil {
			log.Println(err)
		}

		log.Printf("Value from msgpack: %v", item.Foo)

		reply := "ok"
		if err := socket.Send(zmq.NewMsgString(reply)); err != nil {
			return fmt.Errorf("sending reply: %w", err)
		}
	}
}

func main() {
	var args struct {
		Mode    string `arg:"required"`
		Message string
	}

	arg.MustParse(&args)

	if "server" == args.Mode {
		if err := hwserver(); err != nil {
			log.Fatal(err)
		}
	}

	if "client" == args.Mode {
		item := Item{Foo: args.Message}

		if err := hwclient(item); err != nil {
			log.Fatalf("hwclient: %v", err)
		}
	}

}
