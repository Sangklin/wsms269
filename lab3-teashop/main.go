package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	middleware "github.com/oapi-codegen/nethttp-middleware"

	"teashop/api"
)

func main() {
	handler, err := newHandler(NewShop())
	if err != nil {
		log.Fatalf("อ่าน openapi.yaml ไม่ได้: %v", err)
	}
	log.Println("Tea Shop API พร้อมที่ http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}

func newHandler(shop *Shop) (http.Handler, error) {
	spec, err := openapi3.NewLoader().LoadFromFile("openapi.yaml")
	if err != nil {
		return nil, err
	}
	validator := middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{
		DoNotValidateServers: true,
		ErrorHandlerWithOpts: writeProblem,
	})
	handler := api.NewStrictHandler(shop, nil)
	mux := http.NewServeMux()
	api.HandlerFromMux(handler, mux)

	return validator(mux), nil
}

func writeProblem(_ context.Context, err error, w http.ResponseWriter, _ *http.Request, opts middleware.ErrorHandlerOpts) {
	status := opts.StatusCode
	if status == http.StatusBadRequest {
		status = http.StatusUnprocessableEntity
	}
	detail, _, _ := strings.Cut(err.Error(), "\n")
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(problem("invalid-input", "ค่าที่ส่งมาผิดกติกา", status, detail))
}
