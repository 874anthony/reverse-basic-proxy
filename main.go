package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

type RequestLine struct {
	Method  string
	Path    string
	Version string
}

func main() {
	server := listen()

	for {
		conn, err := server.Accept()

		if err != nil {
			fmt.Println("There was a problem accepting a new connection")
		}

		reader := bufio.NewReader(conn)
		req, err := parseRequestLine(reader)

		if err != nil {
			fmt.Println("invalid request:", err)
			return
		}

		logRequest(conn, req)
		printResponse(conn)
	}
}

func listen() net.Listener {
	server, err := net.Listen("tcp", ":8080")

	if err != nil {
		fmt.Println("There was a problem initializing reverse proxy")
	}

	fmt.Println("Reverse proxy started at port 8080")

	return server
}

func parseRequestLine(reader *bufio.Reader) (*RequestLine, error) {
	line, err := reader.ReadString('\n')

	if err != nil {
		return nil, err
	}

	fields := strings.Fields(line) // GET / HTTP/1.1

	if len(fields) != 3 {
		return nil, fmt.Errorf("Invalid request line")
	}

	return &RequestLine{
		Method:  fields[0],
		Path:    fields[1],
		Version: fields[2],
	}, nil

}

func logRequest(conn net.Conn, req *RequestLine) {
	fmt.Printf(
		"%s %s from %s\n",
		req.Method,
		req.Path,
		conn.RemoteAddr().String(),
	)
}

func printResponse(conn net.Conn) {
	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: 18\r\n" +
		"\r\n" +
		"Hello from server!"

	conn.Write([]byte(response))
}
