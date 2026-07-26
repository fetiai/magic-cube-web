package api

import (
	"time"

	"github.com/gofiber/fiber/v3"
)

// fiberTestConfig bounds app.Test so a hung handler fails the test rather
// than blocking the suite. Fiber v3 takes a config struct here; v2 took a
// bare timeout.
var fiberTestConfig = fiber.TestConfig{Timeout: 30 * time.Second}
