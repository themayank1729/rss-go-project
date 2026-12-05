package auth

import (
	"errors"
	
	"net/http"
	"strings"
)

//GetAPIKey extracts an API key from headers of an HTTP request
//example  :
//Authorization : ApiKey {insert apikey here} -- first is string "APIKey" and second is real api key in bracket


func GetAPIKey(headers http.Header) (string ,error){
val :=  headers.Get("Authorization")
if val == ""{
	return "", errors.New("no authentication info found")
}

vals := strings.Split(val," ")
//fmt.Println(vals[0])
//fmt.Println(vals[1])
if len(vals) != 2{
	return "",errors.New("malformed auth header")
}
 if vals[0] != "ApiKey"{
	return "",errors.New("malformed first part of auth header")
 }
 return vals[1],nil
}