package maritaca_sdk

import (
  "testing"
  //"fmt"
  //"os"
)

var platform = "MARITACA"
var env_name = platform + "_API_KEY" 

func TestGetPlatformKeyNotSet(t *testing.T){
  _, err := getPlatformKey(env_name)
  if err == nil {
    t.Errorf("Enviroment variable set")
  }
}

func TestGetPlatformKeyEmpty(t * testing.T){
  t.Setenv(env_name, "")
  keyValue, err := getPlatformKey(env_name)
  
  if err == nil {
    t.Errorf("Enviroment variable set")
  }

  if keyValue != "" {
    t.Errorf("%q should be empty", env_name)
  }
}
