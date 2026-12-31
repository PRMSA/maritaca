package environment

import (
  "strings"
)

func GetPlatformBaseURL(name string) (key string, err error) {
  envName := strings.ToUpper(name) + "_BASE_URL"
  
  return getEnvironmentValueOf(envName)
}

