package jmap

import (
	"encoding/json"
	"testing"
)

func TestCoreCapability(t *testing.T) {
	c := &CoreCapability{}
	if c.URI() != CoreURI {
		t.Errorf("URI() = %q, want %q", c.URI(), CoreURI)
	}

	newCap := c.New()
	if _, ok := newCap.(*CoreCapability); !ok {
		t.Errorf("New() type = %T, want *CoreCapability", newCap)
	}
}

func TestCoreCapabilityJSON(t *testing.T) {
	jsonStr := `{
		"maxSizeUpload": 50000000,
		"maxConcurrentUpload": 8,
		"maxSizeRequest": 10000000,
		"maxConcurrentRequests": 8,
		"maxCallsInRequest": 32,
		"maxObjectsInGet": 256,
		"maxObjectsInSet": 128,
		"collationAlgorithms": ["i;ascii-numeric", "i;unicode-casemap"]
	}`

	var cc CoreCapability
	if err := json.Unmarshal([]byte(jsonStr), &cc); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if cc.MaxSizeUpload != 50000000 {
		t.Errorf("MaxSizeUpload = %d", cc.MaxSizeUpload)
	}
	if cc.MaxConcurrentUpload != 8 {
		t.Errorf("MaxConcurrentUpload = %d", cc.MaxConcurrentUpload)
	}
	if cc.MaxCallsInRequest != 32 {
		t.Errorf("MaxCallsInRequest = %d", cc.MaxCallsInRequest)
	}
	if cc.MaxObjectsInGet != 256 {
		t.Errorf("MaxObjectsInGet = %d", cc.MaxObjectsInGet)
	}
	if len(cc.CollationAlgorithms) != 2 {
		t.Errorf("CollationAlgorithms len = %d", len(cc.CollationAlgorithms))
	}
}

func TestEchoMethod(t *testing.T) {
	echo := &Echo{}
	if echo.Name() != "Core/echo" {
		t.Errorf("Name() = %q", echo.Name())
	}
	if len(echo.Requires()) != 1 || echo.Requires()[0] != CoreURI {
		t.Errorf("Requires() = %v", echo.Requires())
	}
}

func TestEchoResponse(t *testing.T) {
	resp := &EchoResponse{}
	if resp.Name() != "Core/echo" {
		t.Errorf("Name() = %q", resp.Name())
	}
}

func TestRegisterCore(t *testing.T) {
	// Clear first
	delete(capabilityRegistry, CoreURI)
	delete(methodRegistry, "Core/echo")

	RegisterCore()

	if _, ok := capabilityRegistry[CoreURI]; !ok {
		t.Error("CoreCapability not registered")
	}
	if _, ok := methodRegistry["Core/echo"]; !ok {
		t.Error("Core/echo not registered")
	}

	// Clean up
	delete(capabilityRegistry, CoreURI)
	delete(methodRegistry, "Core/echo")
}

func TestStateChangeJSON(t *testing.T) {
	jsonStr := `{
		"@type": "StateChange",
		"changed": {
			"acc1": {
				"Email": "s100",
				"Mailbox": "s200"
			}
		}
	}`

	var sc StateChange
	if err := json.Unmarshal([]byte(jsonStr), &sc); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if sc.Type != "StateChange" {
		t.Errorf("Type = %q", sc.Type)
	}
	if len(sc.Changed) != 1 {
		t.Fatalf("Changed len = %d", len(sc.Changed))
	}

	ts, ok := sc.Changed[ID("acc1")]
	if !ok {
		t.Fatal("acc1 not in Changed")
	}
	if ts["Email"] != "s100" {
		t.Errorf("Email state = %q", ts["Email"])
	}
	if ts["Mailbox"] != "s200" {
		t.Errorf("Mailbox state = %q", ts["Mailbox"])
	}
}

func TestPushSubscriptionMethods(t *testing.T) {
	get := &PushSubscriptionGet{}
	if get.Name() != "PushSubscription/get" {
		t.Errorf("Get.Name() = %q", get.Name())
	}

	set := &PushSubscriptionSet{}
	if set.Name() != "PushSubscription/set" {
		t.Errorf("Set.Name() = %q", set.Name())
	}
}

func TestRegisterAll(t *testing.T) {
	// Clear
	delete(capabilityRegistry, CoreURI)
	delete(methodRegistry, "Core/echo")
	delete(methodRegistry, "PushSubscription/get")
	delete(methodRegistry, "PushSubscription/set")

	RegisterAll()

	if _, ok := capabilityRegistry[CoreURI]; !ok {
		t.Error("CoreCapability not registered")
	}
	if _, ok := methodRegistry["Core/echo"]; !ok {
		t.Error("Core/echo not registered")
	}
	if _, ok := methodRegistry["PushSubscription/get"]; !ok {
		t.Error("PushSubscription/get not registered")
	}
	if _, ok := methodRegistry["PushSubscription/set"]; !ok {
		t.Error("PushSubscription/set not registered")
	}

	// Clean up
	delete(capabilityRegistry, CoreURI)
	delete(methodRegistry, "Core/echo")
	delete(methodRegistry, "PushSubscription/get")
	delete(methodRegistry, "PushSubscription/set")
}
