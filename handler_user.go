package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

 func (apiCfg *apiConfig) haandlerCreateUser(w http.ResponseWriter,r* http.Request){
   
    type paramteres struct{
        Name string `json:name`
    }
    decoder:=json.NewDecoder(r.Body)
params := paramteres{}
   if err:=decoder.Decode(&params);err != nil{
    respondWithError(w,400,fmt.Sprintf("Error parsing json:%v",err))
    return
   }
    
   apiCfg.DB.CreateUser()

    respondWithJSON(w,200,struct{}{})
 }