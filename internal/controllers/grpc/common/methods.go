package common

import (
	"context"
	"fmt"
	"github.com/nurbeknurjanov/go-product-proto/gen/common/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"time"
)

func (h *CommonGrpcHandler) GetHello(ctx context.Context, _ *emptypb.Empty) (*commonv1.HelloMessage, error) {
	anyProtoValue, _ := anypb.New(&commonv1.GetAccessTokenResponse{Token: "hello token nurbek"})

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
		"name":   "Nurbek2",
		"active": true,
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
		Id:            int32(1),
		Id2:           int64(2),
		Id3:           float64(3.3), //double
		Id4:           float32(4.4), //float
		AnyProtoValue: anyProtoValue,
		AnyGoValue:    anyGoValue,
		JsonValue:     jsonValue,
		Status:        commonv1.Status_STATUS_ACTIVE,
		Time:          t,
		Person:        &p,
	}, nil
}

func (h *CommonGrpcHandler) GetTheSameHello(ctx context.Context, i *commonv1.HelloMessage) (*commonv1.HelloMessage, error) {
	resp := &commonv1.HelloMessage{}
	resp.Id = i.GetId()
	resp.Id2 = 2
	//resp.Id2 = i.Id2
	resp.Id3 = i.Id3
	resp.Id4 = i.Id4
	resp.Name = new(string)
	*resp.Name = "Mr " + i.GetName()
	//*resp.Name = "Mr " + *i.Name

	//return nil, status.Errorf(codes.InvalidArgument, "поле AnyProtoValue: %v", "Плохое")

	/*anyProtoValue, err := i.AnyProtoValue.UnmarshalNew()
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "поле AnyProtoValue: %v", err)
	}
	//в Any может лежать любой зарегистрированный тип, поэтому проверяем, а не кастуем напрямую
	tokenResp, ok := anyProtoValue.(*commonv1.GetAccessTokenResponse)
	if !ok {
		return nil, status.Errorf(codes.InvalidArgument, "поле AnyProtoValue: ожидался common.v1.GetAccessTokenResponse, получен %s", anyProtoValue.ProtoReflect().Descriptor().FullName())
	}
	fmt.Println("Token", tokenResp.Token)
	resp.AnyProtoValue = i.AnyProtoValue*/

	/*resp.AnyGoValue = i.AnyGoValue
	fmt.Println("any go value", resp.AnyGoValue.AsInterface().(map[string]any)["name"])*/

	resp.JsonValue = i.JsonValue
	jsonValue := i.GetJsonValue().AsMap()
	fmt.Println("json value", jsonValue["name"])

	resp.Status = i.Status
	resp.Time = i.Time
	resp.Person = i.Person

	//anyGoValue := structpb.NewStringValue("Halk" + i.AnyGoValue.AsInterface().(map[string]any)["name"].(string))
	resp.AnyGoValue = i.AnyGoValue
	//resp.AnyGoValue = structpb.NewStringValue("Halk")

	//fmt.Println(i.Arr == nil)
	resp.Arr = append(i.Arr, 10, 20, 30)
	return resp, nil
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
    "anyProtoValue": {
        "type_url": "type.googleapis.com/common.v1.GetAccessTokenResponse",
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

/*
{
    "id3": "333",
    "id4": 444,
    "name":"Nurbek3",
    "anyGoValue":"Go go go",
    "jsonValue": {
        "name": "Nurbek4"
    },
    "status": "STATUS_ACTIVE",
    "time": "2026-12-06T12:34:56Z",
    "person": {
        "name": "Nurbek",
        "age": 40
    },
    "arr": [1, 2, 3]
}

400 status code
{
"code": 3,
"message": "поле AnyProtoValue: Плохое",
"details": []
}*/
