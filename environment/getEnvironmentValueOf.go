package environment

import (
  "fmt"
  "os"
)

func getEnvironmentValueOf(envName string) (value string, err error) {
  value, exists := os.LookupEnv(envName)
  if !exists {
    err = fmt.Errorf("variable %q is not set", envName)
  }else if value == "" {
    err = fmt.Errorf("variable %q is set, but empty", envName)
  }

  return
}
