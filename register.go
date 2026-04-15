package jmap

// RegisterAll registers all capabilities and methods defined in the root
// jmap package (Core, Push, WebSocket, VAPID). Sub-packages have their
// own Register() functions that should be called separately.
func RegisterAll() {
	RegisterCore()
	RegisterPush()
	RegisterWebSocket()
	RegisterVAPID()
}
