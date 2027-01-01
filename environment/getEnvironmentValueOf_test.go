package environment

import (
  "os"
  "testing"
)

func TestGetEnvironmentValueOf(t *testing.T) {
  const envName = "MARITACA_API_KEY"

  t.Run("key not set", func(t *testing.T) {
    t.Setenv(envName, "")
    os.Unsetenv(envName)  

    _, err := getEnvironmentValueOf(envName)
    if err == nil {
      t.Errorf("expected error when %q is not set, got nil", envName)
    }
  })

  t.Run("key empty", func(t *testing.T) {
    t.Setenv(envName, "")

    keyValue, err := getEnvironmentValueOf(envName)
    if err == nil {
      t.Errorf("expected error when %q is empty, got nil", envName)
    }
    if keyValue != "" {
      t.Errorf("expected empty value for %q, got %q", envName, keyValue)
    }
  })

  t.Run("success reading value", func(t *testing.T) {
    expected := "as-1234"
    t.Setenv(envName, expected)

    keyValue, err := getEnvironmentValueOf(envName)
    if err != nil {
      t.Fatalf("unexpected error: %v", err)
    }
    if keyValue != expected {
      t.Errorf("expected %q, got %q", expected, keyValue)
    }
  })
}
