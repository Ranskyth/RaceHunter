package main

import (
	"fmt"
	"net/http"
	"sync"
)

type Headers struct {
	Key   string
	Value string
}

func main() {
	var wg sync.WaitGroup
	url := ""
	var requests = 10

	wg.Add(requests)
	for range requests {
		go func() {
			defer wg.Done()
			headers := map[string]string{
				"Cookie": "",
			}
			req, err := http.NewRequest("GET", url, nil)
	
			if err != nil {
				panic(err)
			}
	
			for key, value := range headers {
				req.Header.Set(key, value)
			}
	
			client := &http.Client{}
			res, err := client.Do(req)
	
			if err != nil{
				fmt.Println(err)
			}
	
			defer res.Body.Close()
	
			fmt.Println("Status: ", res.StatusCode)
		}()
	}

	wg.Wait()
}
