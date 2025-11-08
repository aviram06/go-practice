package main

import (
	"context"
	"fmt"
	"log"
	"time"

	pb "grpc/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	req := &pb.UserRequest{
		RequestType: "get_user",
	}

	resp, err := client.GetUser(ctx, req)
	if err != nil {
		log.Fatalf("Could not get user: %v", err)
	}

	fmt.Printf("First Name: %s\n", resp.Fname)
	fmt.Printf("Last Name: %s\n", resp.Lname)
}
