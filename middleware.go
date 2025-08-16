package main

import (
	"net/http"

	"github.com/shemaIkuzwe/scratch/internal/auth"
	"github.com/shemaIkuzwe/scratch/internal/database"
)

type authHandler func (http.ResponseWriter,*http.Request,database.User)

func (ctx *apiConfig) middleware(handler authHandler)http.HandlerFunc{
 return  func(w http.ResponseWriter, r *http.Request) {
	 apiKey,err := auth.GetApiKey(r.Header)
	  if err !=nil{
		respondWithError(w,403,"un authorized")
		return
	}
   user,dbError := ctx.DB.GetUserByApiKey(r.Context(),apiKey)
   if dbError !=nil{
	respondWithError(w,404,"user not found")
	return
   }
   handler(w,r,user)
 }
}