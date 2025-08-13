package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	url := "https://ps.bitsathy.ac.in/api/ps_v2/courses/register"

	client := &http.Client{
		Timeout: 5 * time.Second, 
	}

	requestBody, err := json.Marshal(map[string]int{"skill_id": 710})
	if err != nil {
		log.Fatalf("Error encoding request body: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
	req.Header.Set("Accept-Language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("Cookie", "_ga=GA1.1.789714043.1733814229; g_state={\"i_l\":0}; wiki_wiki_UserName=Priyadarshan.cs22%40bitsathy.ac.in; wiki_wiki_UserID=8706; _ga_932N0RG84K=GS1.1.1742272744.2.1.1742273124.0.0.0; PS=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6IlBSSVlBREFSU0hBTiBCIiwiZW1haWwiOiJwcml5YWRhcnNoYW4uY3MyMkBiaXRzYXRoeS5hYy5pbiIsInVzZXJfaWQiOiI3Mzc2MjIxQ1MyNjkiLCJyb2xlX2lkIjoyLCJkZXB0IjoiMTIiLCJ5ZWFyIjoiSUlJIiwieWVhcl9ncm91cCI6IklJSSIsImV4cCI6MTc0NDEyODQ2NH0.hp1ouD6HglCBgmMdd_1azcaQEKWOjS65sN_Kxm-t0ww")
	req.Header.Set("Referer", "https://ps.bitsathy.ac.in/my-course")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")

	fmt.Println("--- Sending POST Request ---")
	fmt.Println("----------------------------")

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error executing request: %v", err)
	}
	defer resp.Body.Close()

	fmt.Printf("--- Received Response ---\n")
	fmt.Printf("Status Code: %d %s\n", resp.StatusCode, resp.Status)
	fmt.Println("Headers:")
	for name, values := range resp.Header {
		for _, value := range values {
			fmt.Printf("  %s: %s\n", name, value)
		}
	}
	fmt.Println("-----------------------")

	if resp.StatusCode != http.StatusOK {
		log.Printf("Request failed with status code: %d", resp.StatusCode)
		bodyBytes, _ := io.ReadAll(resp.Body)
		fmt.Println("\nResponse Body (on error, potentially compressed):")
		fmt.Println(string(bodyBytes))
		return
	}

	var reader io.Reader = resp.Body

	if resp.Header.Get("Content-Encoding") == "gzip" {
		fmt.Println("Content-Encoding is gzip, attempting manual decompression...")
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			log.Printf("Error creating gzip reader: %v. Trying to read raw body.", err)
		} else {
			defer gzipReader.Close()
			reader = gzipReader
			fmt.Println("Gzip reader created successfully.")
		}
	} else {
		fmt.Println("Content-Encoding is not gzip, reading body directly.")
	}

	decompressedBytes, err := io.ReadAll(reader)
	if err != nil {
		log.Fatalf("Error reading response body (after potential decompression): %v", err)
	}

	fmt.Println("\nResponse Body (decompressed):")
	fmt.Println(string(decompressedBytes))

	if resp.Header.Get("Content-Type") == "application/json; charset=utf-8" {
		fmt.Println("\n--- Parsing JSON ---")
		var jsonData interface{}
		err = json.Unmarshal(decompressedBytes, &jsonData)
		if err != nil {
			log.Printf("Error unmarshalling JSON: %v", err)
		} else {
			prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
			if err != nil {
				log.Printf("Error formatting JSON for printing: %v", err)
				fmt.Printf("%+v\n", jsonData)
			} else {
				fmt.Println(string(prettyJSON))
			}
		}
		fmt.Println("--------------------")
	}
}



// package main

// import (
// 	"compress/gzip"
// 	"encoding/json" 
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"
// 	"time"
// )

// func main() {
// 	url := "https://ps.bitsathy.ac.in/api/ps_v2/courses/register"

// 	client := &http.Client{
// 		Timeout: 1 * time.Second,
// 	}

// 	req, err := http.NewRequest("GET", url, nil)
// 	if err != nil {
// 		log.Fatalf("Error creating request: %v", err)
// 	}

// 	req.Header.Set("Accept", "application/json, text/plain, */*")
// 	req.Header.Set("Accept-Encoding", "gzip, deflate, br, zstd")
// 	req.Header.Set("Accept-Language", "en-GB,en-US;q=0.9,en;q=0.8")
// 	req.Header.Set("Cookie", "_ga=GA1.1.789714043.1733814229; g_state={\"i_l\":0}; wiki_wiki_UserName=Priyadarshan.cs22%40bitsathy.ac.in; wiki_wiki_UserID=8706; _ga_932N0RG84K=GS1.1.1742272744.2.1.1742273124.0.0.0; PS=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6IlBSSVlBREFSU0hBTiBCIiwiZW1haWwiOiJwcml5YWRhcnNoYW4uY3MyMkBiaXRzYXRoeS5hYy5pbiIsInVzZXJfaWQiOiI3Mzc2MjIxQ1MyNjkiLCJyb2xlX2lkIjoyLCJkZXB0IjoiMTIiLCJ5ZWFyIjoiSUlJIiwieWVhcl9ncm91cCI6IklJSSIsImV4cCI6MTc0NDAyNzA2OH0.IcKibDL0Xm3f1o0FQWrCJO76XUKcg1VY7lgYC3MNV6s")
// 	req.Header.Set("Referer", "https://ps.bitsathy.ac.in/my-course")
// 	req.Header.Set("Postman-Token", "")
// 	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/134.0.0.0 Safari/537.36")
// 	req.Header.Set("Sec-Ch-Ua", `"Chromium";v="134", "Not:A-Brand";v="24", "Google Chrome";v="134"`)
// 	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
// 	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
// 	req.Header.Set("Sec-Fetch-Dest", "empty")
// 	req.Header.Set("Sec-Fetch-Mode", "cors")
// 	req.Header.Set("Sec-Fetch-Site", "same-origin")



// 	fmt.Println("--- Sending Request ---")
// 	fmt.Println("-----------------------")

// 	resp, err := client.Do(req)
// 	if err != nil {
// 		log.Fatalf("Error executing request: %v", err)
// 	}
// 	defer resp.Body.Close() 

// 	fmt.Printf("--- Received Response ---\n")
// 	fmt.Printf("Status Code: %d %s\n", resp.StatusCode, resp.Status)
// 	fmt.Println("Headers:")
// 	for name, values := range resp.Header {
// 		for _, value := range values {
// 			fmt.Printf("  %s: %s\n", name, value)
// 		}
// 	}
// 	fmt.Println("-----------------------")

// 	if resp.StatusCode != http.StatusOK {
// 		log.Printf("Request failed with status code: %d", resp.StatusCode)
// 		bodyBytes, _ := io.ReadAll(resp.Body)
// 		fmt.Println("\nResponse Body (on error, potentially compressed):")
// 		fmt.Println(string(bodyBytes))
// 		return
// 	}

// 	var reader io.Reader = resp.Body 

// 	if resp.Header.Get("Content-Encoding") == "gzip" {
// 		fmt.Println("Content-Encoding is gzip, attempting manual decompression...")
// 		gzipReader, err := gzip.NewReader(resp.Body)
// 		if err != nil {
// 			log.Printf("Error creating gzip reader: %v. Trying to read raw body.", err)
// 		} else {
// 			defer gzipReader.Close() 
// 			reader = gzipReader      
// 			fmt.Println("Gzip reader created successfully.")
// 		}
// 	} else {
// 		fmt.Println("Content-Encoding is not gzip, reading body directly.")
// 	}

// 	decompressedBytes, err := io.ReadAll(reader)
// 	if err != nil {
// 		log.Fatalf("Error reading response body (after potential decompression): %v", err)
// 	}

// 	fmt.Println("\nResponse Body (decompressed):")
// 	fmt.Println(string(decompressedBytes)) 


// 	if resp.Header.Get("Content-Type") == "application/json; charset=utf-8" {
// 		fmt.Println("\n--- Parsing JSON ---")
// 		var jsonData interface{} 
// 		err = json.Unmarshal(decompressedBytes, &jsonData)
// 		if err != nil {
// 			log.Printf("Error unmarshalling JSON: %v", err)
// 		} else {
// 			prettyJSON, err := json.MarshalIndent(jsonData, "", "  ")
// 			if err != nil {
// 				log.Printf("Error formatting JSON for printing: %v", err)
// 				fmt.Printf("%+v\n", jsonData)
// 			} else {
// 				fmt.Println(string(prettyJSON))
// 			}
// 		}
// 		fmt.Println("--------------------")
// 	}
// }
