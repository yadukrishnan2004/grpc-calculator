package main

import (
	"context"
	"fmt"
	pb "grpc-day1/proto"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)



func main(){
	con,err:=grpc.NewClient("localhost:50051",grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err !=nil{
		log.Fatal(err)
	}
	defer con.Close()
	clinte:= pb.NewCalculatorServiceClient(con)
	ctx,cancel:=context.WithTimeout(context.Background(),time.Second)
	defer cancel()

	addre,err:=clinte.Add(ctx,&pb.CalRequest{
		A:10,
		B: 5,
	})

	if err!=nil{
		log.Fatal(err)
	}

	fmt.Println("addResult : ",addre)

	subre,err:=clinte.Sub(ctx,&pb.CalRequest{
		A: 10,
		B: 0,
	})
	if err !=nil{
		log.Fatal(err)
	}
	fmt.Println("substraction result :",subre)
}