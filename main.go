package main

import (
	"log"
	"net"
	"strconv"
	"strings"
)

func main(){
	//! without handling errors
	// set up the server
	//! Network endpoint: IP address and port
	server, err := net.Listen("tcp", "127.0.0.1:3000") // Create a istining socket: ask the kernel to listen for TCP connections.
	log.Println("before accepting")

	if err != nil {
		log.Fatal("Error starting the server", err)
	}
	
	for {
		// set up connection to server
		connection, err := server.Accept() // Wait for a client: wait until a TCP connection is available.
		if err != nil {
			log.Panic("Connection error!", err)
			break
		}
		// recieve the request
		var b [1024]byte
		numbOfBytes, err :=  connection.Read(b[:]) // Receive data: read available bytes from the established connection.
		if  err != nil {
			log.Panic(err)
		}
		log.Println("number of bytes: %i", numbOfBytes);
		// parse request into string
		// Convert bytes into a string: 
		req := string(b[0:numbOfBytes]) // sub-slice
		log.Println(req)
		jsonRes := `{"name": "Maria", "age": 17}`
		resLength := len(jsonRes)
		// Examine the received string: check whether the received string starts with a particular sequence of characters.
		//! HTTP endpoint - method and path
		if strings.HasPrefix(req, "GET /contact HTTP/1.1\r\n"){ //
			response := "HTTP/1.1 200 OK\r\n" +
				"Content-Type: application/json\r\n" +
				"Content-Length: " + strconv.Itoa(resLength) + "\r\n" +
				"\r\n" + jsonRes

			// Go app hands bytes to the operating system (kernel -> trasnmits them by using TCP)
			connection.Write([]byte(response))
			connection.Close()
		} else {
			response := "HTTP/1.1 404 Not Found\r\n" +
				"Content-Length: 0\r\n" +
				"\r\n"
			connection.Write([]byte(response))
			connection.Close()
		}
		
	}


	log.Println("after accepting!")
}
	// c.Header()
// 	return
	


// 	// http.HandleFunc("GET /contact", func(w http.ResponseWriter, r *http.Request) {
// 	// 	w.Header().Add("Content-Type", "application/json") // MIME type!
// 	// 	w.Write([]byte(`{"name": "leandro", "age": 17}`))
// 	// }) 
// 	log.Println("running!")
// 	// http.ListenAndServe("127.0.0.1:3001", nil)
// }