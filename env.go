package maritaca_sdk

import (
  "os"
  "strings"
  "fmt"
)

func getPlatformKey(name string) (key string, err error) {
  env_name := strings.ToUpper(name) + "_API_KEY"
  key, ok := os.LookupEnv(env_name)

  if key == "" {
    err = fmt.Errorf("environment variable %q empty", env_name)
  }

  if !ok {
    err = fmt.Errorf("environment variable %q not set", env_name)
  }
  
  return
}
