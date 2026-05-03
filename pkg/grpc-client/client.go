package grpc_client

import (
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewGrpcClientConn(params Params) (*grpc.ClientConn, error) {
	clientConn, err := grpc.NewClient(params.Host+":"+params.Port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("grpc client connect: %w", err)
	}
	return clientConn, nil
}

/*resp, err := client.CreateUser(ctx, req)
if err != nil {
	st, ok := status.FromError(err)
	if !ok {
		// это не gRPC ошибка
		log.Fatal(err)
	}

	fmt.Println("Message:", st.Message())
	fmt.Println("Code:", st.Code())

	for _, detail := range st.Details() {
		switch info := detail.(type) {
		case *errdetails.BadRequest:
			for _, v := range info.FieldViolations {
				fmt.Printf("Field: %s, Problem: %s\n", v.Field, v.Description)
			}
		default:
			fmt.Printf("Other detail: %v\n", info)
		}
	}
}
_ = resp*/
