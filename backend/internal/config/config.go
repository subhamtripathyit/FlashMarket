// Reads an environment variable with a fallback for local configuration.

package config

import "os"

func Env(key, fallback string) string {
    if value := os.Getenv(key); value != "" { return value }
    return fallback
}
