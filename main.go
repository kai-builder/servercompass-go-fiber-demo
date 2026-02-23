package main

import (
	"bufio"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type EnvItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// envValue returns the environment variable for the given key, or "Not set" when empty.
func envValue(key string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "Not set"
	}
	return value
}

// loadDotEnv reads key=value pairs from the given file and sets them if not already present.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func main() {
	loadDotEnv(".env")

	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	publicKeys := []string{"APP_NAME", "API_URL", "ENVIRONMENT", "VERSION"}

	app.Get("/", func(c *fiber.Ctx) error {
		items := make([]EnvItem, 0, len(publicKeys))
		for _, key := range publicKeys {
			items = append(items, EnvItem{Key: key, Value: envValue(key)})
		}

		rows := ""
		for _, item := range items {
			valueClass := "value"
			if item.Value == "Not set" {
				valueClass = "value not-set"
			}
			rows += `<div class="env"><div class="key">` + item.Key + `</div><div class="` + valueClass + `">` + item.Value + `</div></div>`
		}

		html := strings.ReplaceAll(indexTemplate, "{{ROWS}}", rows)
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(html)
	})

	app.Get("/api/env", func(c *fiber.Ctx) error {
		items := make([]EnvItem, 0, len(publicKeys))
		for _, key := range publicKeys {
			items = append(items, EnvItem{Key: key, Value: envValue(key)})
		}
		return c.JSON(fiber.Map{"envs": items})
	})

	// Health check endpoint - required for container orchestration
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "servercompass-go-fiber-demo"})
	})

	// The private variables are intentionally not exposed to the browser; they would be used server-side only.

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	app.Listen(":" + port)
}

const indexTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Server Compass Demo - Environment Variables</title>
    <style>
        :root { --bg:#0c1427; --surface:#121c33; --text:#e9efff; --muted:#7a8fb5; --accent:#5ba3ff; --accent-2:#7fb7ff; --border:#1e2d4a; --warning:#f7b733; }
        * { box-sizing: border-box; }
        body { font-family: Arial, sans-serif; background: var(--bg); color: var(--text); margin: 0; padding: 0; }
        header { padding: 24px 32px; background: linear-gradient(135deg, #0f1f3a, var(--bg)); border-bottom: 1px solid var(--border); }
        .eyebrow { font-size: 12px; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase; color: var(--accent-2); margin-bottom: 6px; }
        h1 { margin: 0 0 4px; font-size: 22px; letter-spacing: 0.2px; }
        .meta { font-size: 13px; color: var(--muted); }
        main { padding: 32px; max-width: 720px; margin: 0 auto; }
        section { background: var(--surface); border: 1px solid var(--border); border-radius: 12px; padding: 24px; box-shadow: 0 12px 30px rgba(0,0,0,0.25); }
        .env { display: flex; justify-content: space-between; padding: 12px 0; border-bottom: 1px solid var(--border); }
        .env:last-of-type { border-bottom: none; }
        .key { font-weight: 600; color: var(--accent-2); }
        .value { color: var(--text); }
        .not-set { color: var(--warning); }
        .api-hint { margin-top: 16px; font-size: 14px; color: var(--accent); }
        .footer { margin-top: 24px; font-size: 13px; color: var(--muted); text-align: center; }
        .footer a { color: var(--accent-2); text-decoration: none; }
        @media (max-width: 640px) {
            main { padding: 24px; }
            section { padding: 20px; }
            .env { flex-direction: column; gap: 6px; }
        }
    </style>
</head>
<body>
    <header>
        <div class="eyebrow">Go Fiber demo</div>
        <h1>Server Compass &mdash; Environment Variables</h1>
        <div class="meta">Served by Go Fiber &middot; Only public variables are shown here. Private server values stay on the backend.</div>
    </header>
    <main>
        <section>
            {{ROWS}}
            <div class="api-hint">Try the JSON view at <code>/api/env</code>.</div>
        </section>
        <div class="footer">Deployed with <a href="https://servercompass.app/" target="_blank" rel="noopener">Server Compass</a> &mdash; the modern way to self host Go applications on your own VPS.</div>
    </main>
</body>
</html>`
