package particle

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"
	"time"

	"github.com/jamesryancoleman/bos/common"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func getTestUris(t *testing.T) []string {
	deviceID := os.Getenv("DEVICE_ID")
	if deviceID == "" {
		fmt.Printf("DEVICE_ID not set in env")
		t.FailNow()
	}

	// change these per your environment
	vars := []string{
		"HP_Temp-Up",
		"HP_Temp-Down",
		"HeatPump",
	}

	uris := []string{
		fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, vars[0]),
		fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, vars[1]),
		fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, vars[2]),
	}
	return uris
}

func TestPrintNil(t *testing.T) {
	fmt.Printf("%v\n", nil)
}

func TestGet(t *testing.T) {
	s := NewServer("0.0.0.0:50070")

	// set up connection to server
	conn, err := grpc.NewClient(s.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect >> %s", err.Error())
	}
	defer conn.Close()
	c := common.NewDeviceControlClient(conn)

	// issue Get rpc
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	r, err := c.Get(ctx, &common.GetRequest{
		Header: &common.Header{Src: "test.local", Dst: s.Addr},
		Keys:   getTestUris(t)})
	if err != nil {
		fmt.Println(err.Error())
		t.Fail()
	}
	for i, p := range r.GetPairs() {
		if p.GetError() > 0 {
			fmt.Printf("pair %d: error %d '%s'\n", i, p.GetError(), p.GetErrorMsg())
		} else {
			fmt.Printf("pair %d: %v\n", i, p)
		}
	}
}

// this function is used to validate you can write a
func TestSet(t *testing.T) {
	s := NewServer("0.0.0.0:50070")

	// build the query
	deviceID := os.Getenv("DEVICE_ID")
	if deviceID == "" {
		t.Skip("DEVICE_ID must be set")
	}

	function := os.Getenv("FUNC")
	if function == "" {
		t.Skip("FUNC must be set")
	}

	arg := os.Getenv("ARG")

	// set up connection to server
	conn, err := grpc.NewClient(s.Addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect >> %s", err.Error())
	}
	defer conn.Close()
	c := common.NewDeviceControlClient(conn)

	// issue Get rpc
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	r, err := c.Set(ctx, &common.SetRequest{
		Header: &common.Header{Src: "test.local", Dst: s.Addr},
		Pairs: []*common.SetPair{
			{
				Key:   fmt.Sprintf("https://api.particle.io/v1/devices/%s/%s", deviceID, function),
				Value: arg,
			},
		},
	})
	if err != nil {
		fmt.Println(err.Error())
		t.Fail()
	}
	for i, p := range r.GetPairs() {
		if p.GetError() > 0 {
			fmt.Printf("pair %d: error %d '%s'\n", i, p.GetError(), p.GetErrorMsg())
		} else {
			fmt.Printf("pair %d: %v\n", i, p)
		}
	}
}
