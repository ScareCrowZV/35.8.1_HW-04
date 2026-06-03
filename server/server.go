package main

import (
	"fmt"
	"math/rand"
	"net"
	"time"
)

const addr = "0.0.0.0:12345"
const proto = "tcp4"

var proverbs = []string{
	"Don't communicate by sharing memory, share memory by communicating.\n",
	"Concurrency is not parallelism.\n",
	"Channels orchestrate; mutexes serialize.\n",
	"The bigger the interface, the weaker the abstraction.\n",
	"Make the zero value useful.\n",
	"interface{} says nothing.\n",
	"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.\n",
	"A little copying is better than a little dependency.\n",
	"Syscall must always be guarded with build tags.\n",
	"Cgo must always be guarded with build tags.\n",
	"Package names are good when they make you type less.\n",
	"Don't just check errors, handle them gracefully.\n",
	"Design the architecture, name the components, document the details.\n",
	"Documentation is for users.\n",
	"Don't panic.\n",
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func main() {
	listener, err := net.Listen(proto, addr)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()

	fmt.Printf("Сервер запущен на порту %s\n", addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}
		go processConnection(conn)
	}
}

func processConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("Подключился клиент: %s\n", conn.RemoteAddr())

	for {
		proverb := proverbs[rng.Intn(len(proverbs))]

		_, err := conn.Write([]byte(proverb))
		if err != nil {
			fmt.Printf("Ошибка при отправке клиенту %s: %v\n", conn.RemoteAddr(), err)
			return
		}

		fmt.Printf("Отправили поговорку клиенту %s\n", conn.RemoteAddr())

		time.Sleep(3 * time.Second)
	}
}
