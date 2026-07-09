package particle

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"testing"

	"github.com/jamesryancoleman/bos/common"
)

// redirectTransport rewrites requests to point at a test server instead of
// the real Particle API, so GetVariable can be tested without network access.
type redirectTransport struct {
	target *url.URL
}

func (rt *redirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = rt.target.Scheme
	clone.URL.Host = rt.target.Host
	return http.DefaultTransport.RoundTrip(clone)
}

func TestGetVariableIntegration(t *testing.T) {
	// token := os.Getenv("PARTICLE_TOKEN")
	token, err := GetAccessToken()
	if err != nil {
		fmt.Println("failed to get access token")
		t.FailNow()
	}
	deviceID := os.Getenv("DEVICE_ID")
	if deviceID == "" {
		t.Skip("DEVICE_ID must be set")
	}

	vars := []string{"HP_Temp-Up", "HP_Temp-Down", "HeatPump"}

	for i, label := range vars {
		got, err := GetVariable(deviceID, label, token)
		if err != nil {
			t.Errorf("[%d] GetVariable(%q) error: %v", i+1, label, err)
			continue
		}
		t.Logf("[%d] %s = %v", i+1, label, got)
	}
}

func TestGetVariableGeneric(t *testing.T) {
	// token := os.Getenv("PARTICLE_TOKEN")
	token, err := GetAccessToken()
	if err != nil {
		fmt.Println("failed to get access token")
		t.FailNow()
	}
	deviceID := os.Getenv("DEVICE_ID")
	if deviceID == "" {
		t.Skip("DEVICE_ID must be set")
	}

	varName := os.Getenv("VARIABLE")
	if deviceID == "" {
		t.Skip("DEVICE_ID must be set")
	}

	got, err := GetVariable(deviceID, varName, token)
	if err != nil {
		t.Errorf("GetVariable(%q) error: %v", varName, err)
	}
	t.Logf("%s = %v", varName, got)
}

func TestCallFunctionGeneric(t *testing.T) {
	token, err := GetAccessToken()
	if err != nil {
		fmt.Println("failed to get access token")
		t.FailNow()
	}
	deviceID := os.Getenv("DEVICE_ID")
	if deviceID == "" {
		t.Skip("DEVICE_ID must be set")
	}

	function := os.Getenv("FUNC")
	if function == "" {
		t.Skip("FUNC must be set")
	}

	arg := os.Getenv("ARG")

	url := buildFuncUrl(deviceID, function)
	got, err := CallFunction(url, arg, token)
	if err != nil {
		t.Errorf("CallFunction(%q) error: %v", function, err)
	}
	t.Logf("%s(%q) = %d", function, arg, got)
}

func TestParseUri(t *testing.T) {
	deviceID := "a_device_id"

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

	for i, u := range uris {
		fmt.Printf("[%d] '%s'\n", i+1, u)
		dev, varName, err := ParseUri(u)
		if err != nil {
			t.Errorf("[%d] ParseUri error: %v", i+1, err)
			continue
		}
		if dev != deviceID {
			t.Errorf("[%d] device: got %q, want %q", i+1, dev, deviceID)
		}
		if varName != vars[i] {
			t.Errorf("[%d] var: got %q, want %q", i+1, varName, vars[i])
		}
	}
}

func TestGetToken(t *testing.T) {
	// read the particle token
	var c = common.NewRedisClient()
	tokenKey := common.RedisKey{
		Ns:    common.DriversNamespace,
		Scope: ParticleScope,
		Key:   TokenKey,
	}
	token, err := c.Get(tokenKey)
	if err != nil {
		fmt.Println(err.Error())
		t.FailNow()
	}
	if token == "" {
		fmt.Printf("No token set at '%s'\n", tokenKey)
		t.FailNow()
	}
	fmt.Printf("the particle access token is: '%s'\n", token)
}
