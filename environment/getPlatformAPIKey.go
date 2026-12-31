package environment

import (
  "strings"
)

func GetPlatformAPIKey(name string) (key string, err error) {
  envName := strings.ToUpper(name) + "_API_KEY"
  
  return getEnvironmentValueOf(envName)
}

