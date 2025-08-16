package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetApiKey(headers http.Header)(string,error){
  val :=headers.Get("Authorization")
  if val==""{
	return  "",errors.New("no Auth found")
  }
  vals :=strings.Split(val," ");
  if len(vals) != 2{
	return  "",errors.New("invalid authorization")
  }
  return  vals[1],nil
}