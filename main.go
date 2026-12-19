// hello is a tiny web server used to test the self-hosted runner setup.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func helloHandler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello from %s\n", version)
	}
}

func main() {
	http.HandleFunc("/", helloHandler(os.Getenv("VERSION")))
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
