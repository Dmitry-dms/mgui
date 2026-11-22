package main

import (
	"io/ioutil"
	"log"
	"net/http"
	"runtime"
)

func main() {
	indexData, err := ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/examples/wasm/site/static/index.html")
	if err != nil {
		log.Fatalf("Could not read index file: %s\n", err)
	}

	wasmExecLocation := runtime.GOROOT() + "/misc/wasm/wasm_exec.js"
	wasmExecData, err := ioutil.ReadFile(wasmExecLocation)
	if err != nil {
		log.Fatalf("Could not read wasm_exec file: %s\n", err)
	}

	//wasmData, err := ioutil.ReadFile("bundle.wasm")
	//if err != nil {
	//	log.Fatalf("Could not read wasm file: %s\n", err)
	//}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		indexData, err = ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/examples/wasm/site/static/index.html")
		if err != nil {
			log.Fatalf("Could not read index file: %s\n", err)
		}
		w.Write(indexData)
	})

	http.HandleFunc("/debug.png", func(w http.ResponseWriter, r *http.Request) {
		indexData, err = ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/debug.png")
		if err != nil {
			log.Fatalf("Could not read index file: %s\n", err)
		}
		w.Write(indexData)
	})
	http.HandleFunc("/test.png", func(w http.ResponseWriter, r *http.Request) {
		indexData, err = ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/test.png")
		if err != nil {
			log.Fatalf("Could not read index file: %s\n", err)
		}
		w.Write(indexData)
	})
	http.HandleFunc("/test.json", func(w http.ResponseWriter, r *http.Request) {
		indexData, err = ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/test.json")
		if err != nil {
			log.Fatalf("Could not read index file: %s\n", err)
		}
		w.Write(indexData)
	})
	http.HandleFunc("/atlas.json", func(w http.ResponseWriter, r *http.Request) {
		indexData, err = ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/atlas.json")
		if err != nil {
			log.Fatalf("Could not read index file: %s\n", err)
		}
		w.Write(indexData)
	})

	http.HandleFunc("/wasm_exec.js", func(w http.ResponseWriter, r *http.Request) {
		w.Write(wasmExecData)
	})

	http.HandleFunc("/bundle.wasm", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/wasm")
		w.WriteHeader(http.StatusOK)
		wasmData, err := ioutil.ReadFile("C:/Users/dmitry/go/src/github.com/Dmitry-dms/mgui/examples/wasm/bundle.wasm")
		if err != nil {
			log.Fatalf("Could not read wasm file: %s\n", err)
		}
		w.Write(wasmData)
	})

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
