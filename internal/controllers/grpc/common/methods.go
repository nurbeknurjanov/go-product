package common

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product-proto/gen/common"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

func (h *CommonGrpcHandler) GetHello(ctx context.Context, _ *emptypb.Empty) (*commonv1.HelloMessage, error) {
	anyProto, _ := anypb.New(&commonv1.TokenResponse{Token: "hello token nurbek"})

	//произвольное JSON-подобное значение: число, строка, bool, null, список, объект
	anyGoValue, _ := structpb.NewValue(map[string]any{"name": "Nurbek"})
	//anyGoValue, _ := structpb.NewValue(1)

	//structVar, _ := structpb.NewStruct(map[string]any{"name": "Nurbek"})
	//anyGoValue := structpb.NewStructValue(structVar)

	//anyGoValue := structpb.NewStringValue("true")
	/*anyGoValue := structpb.NewListValue(&structpb.ListValue{
		Values: []*structpb.Value{
			structpb.NewStringValue("true"),
		},
	})*/
	/*list, _ := structpb.NewList([]any{1, "2"})
	anyGoValue := structpb.NewListValue(list)*/

	var _ *structpb.Value = anyGoValue

	jsonValue, err := structpb.NewStruct(map[string]any{
		"map":   "object",
		"debug": true,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	t := timestamppb.New(time.Now())

	p := commonv1.Person{
		Name: "Nurbek",
	}
	p.Name = "Aida"

	return &commonv1.HelloMessage{
		Id:         int32(1),
		Id2:        int64(2),
		Id3:        float64(3.3), //double
		Id4:        float32(4.4), //float
		AnyProto:   anyProto,
		AnyGoValue: anyGoValue,
		JsonValue:  jsonValue,
		Status:     commonv1.Status_STATUS_ACTIVE,
		Time:       t,
		Person:     &p,
	}, nil
}

func (h *CommonGrpcHandler) GetTheSame(ctx context.Context, m *commonv1.HelloMessage) (*commonv1.HelloMessage, error) {
	fmt.Println("m.Id", m.Id)
	fmt.Println("m.Id2", m.Id2)
	fmt.Println("m.Id3", m.Id3)
	fmt.Println("m.Id4", m.Id4)

	fmt.Println("m.Person.Name", m.Person.Name)

	anyProto, err := m.AnyProto.UnmarshalNew()
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "поле a: %v", err)
	}
	fmt.Println("Token", anyProto.(*commonv1.TokenResponse).Token)

	fmt.Println("Status", m.Status)
	fmt.Println("Status check active", m.Status == commonv1.Status_STATUS_ACTIVE)
	fmt.Println("Status check 1", m.Status == 1)
	fmt.Println("time", m.Time)

	fmt.Println("AnyGoValue name->", m.AnyGoValue.AsInterface().(map[string]any)["name"])
	fmt.Println("AnyGoValue", m.AnyGoValue.GetKind().(*structpb.Value_StructValue).StructValue)
	fmt.Println("AnyGoValue name", m.AnyGoValue.GetKind().(*structpb.Value_StructValue).StructValue.Fields["name"])

	jsonMap := m.JsonValue.AsMap()
	fmt.Println("map", jsonMap)
	fmt.Println("map map", jsonMap["map"])
	fmt.Println("map debug", jsonMap["debug"])

	return m, nil
}

type Person struct {
	Name string
	Age  int64
}

func (h *CommonGrpcHandler) GetTest(ctx context.Context, i *commonv1.TestMessage) (*commonv1.TestMessage, error) {
	resp := &commonv1.TestMessage{}
	resp.Id = i.Id
	str := "Mr " + i.GetSurName()
	resp.SurName = &str
	//fmt.Println("Name1", i.Name)      //nil or address
	//fmt.Println("Name2", i.GetName()) //"" or "Nurbek"

	//fmt.Println("m.Person.Name", i.GetPerson().GetName())
	//fmt.Println("m.Person.Age1", i.GetPerson().Age) // то же самое nil and 0
	//fmt.Println("m.Person.Age2", i.GetPerson().GetAge())

	age := i.GetPerson().GetAge()
	person := &commonv1.Person{
		Name: i.GetPerson().GetName(),
		Age:  &age,
	}
	person.Name = "Mr " + person.Name
	resp.Person = person

	/*fmt.Println("Status", i.Status)
	fmt.Println("Status check active", i.Status == commonv1.Status_STATUS_ACTIVE)
	fmt.Println("Status check 1", i.Status == 1)*/

	//fmt.Println("time", i.Time)
	resp.Time = timestamppb.New(time.Now())
	resp.Arr = append(i.Arr, 10, 20, 30)

	return resp, nil
}

/*
{
    "id": 1,
    "id2": "2",
    "id3": 3.3,
    "id4": 4.400000095367432,
    "anyProto": {
        "type_url": "type.googleapis.com/common.v1.TokenResponse",
        "value": "ChJoZWxsbyB0b2tlbiBudXJiZWs="
    },
    "anyGoValue": {
        "struct_value": {
            "fields": {
                "name": {
                    "string_value": "Nurbek1"
                }
            }
        }
    },
    "jsonValue": {
        "fields": {
            "map": {
                "string_value": "object"
            },
            "debug": {
                "bool_value": true
            }
        }
    },
    "status": "STATUS_ACTIVE",
    "time": {
        "seconds": "1796376104",
        "nanos": 656176978
    },
    "person": {
        "name": "Aida"
    }
}
*/
