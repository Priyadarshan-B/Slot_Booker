package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-co-op/gocron"
)

const (
	courseOrEventID        = "738"
	availableSlotsURLTemplate = "https://ps.bitsathy.ac.in/api/ps_v2/slots/available?id=%s"
	registerURL            = "https://ps.bitsathy.ac.in/api/ps_v2/slots/register"
	registerIDToUse        = 596393 // <-- ** SET YOUR REGISTER ID HERE **
	targetSlotLabel        = "11 Apr 2025 (10:45 am - 12:30 pm)" // <-- ** SET THE EXACT LABEL OF THE SLOT YOU WANT **
	hardcodedCookie          = "g_state={\"i_l\":0}; wiki_wiki_UserName=Priyadarshan.cs22%40bitsathy.ac.in; PS=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6IlBSSVlBREFSU0hBTiBCIiwiZW1haWwiOiJwcml5YWRhcnNoYW4uY3MyMkBiaXRzYXRoeS5hYy5pbiIsInVzZXJfaWQiOiI3Mzc2MjIxQ1MyNjkiLCJyb2xlX2lkIjoyLCJkZXB0IjoiMTIiLCJ5ZWFyIjoiSUlJIiwieWVhcl9ncm91cCI6IklJSSIsImV4cCI6MTc0NDIyMDMyMX0.dalqYQhsGf-oMJJ2pxBt58zR3zUk8h8OAn0r-Q_bO-E" // <-- ** PASTE YOUR ACTUAL COOKIE VALUE HERE **
)

var baseHeaders = map[string]string{
	"Accept":          "application/json, text/plain, */*",
	"Accept-Encoding": "gzip, deflate, br, zstd",
	"Accept-Language": "en-GB,en;q=0.5",
	"Connection":      "keep-alive",
	"Content-Type":    "application/json",
	"Host":            "ps.bitsathy.ac.in",
	"Origin":          "https://ps.bitsathy.ac.in",
	"Sec-Fetch-Dest":  "empty",
	"Sec-Fetch-Mode":  "cors",
	"Sec-Fetch-Site":  "same-origin",
	"User-Agent":      "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:137.0) Gecko/20100101 Firefox/137.0",
}

func getCurrentTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05.000")
}

func fetchAndRegisterTargetSlotJob() {
	fmt.Printf("\n--- Running Job at %s ---\n", getCurrentTimestamp())
	jobStartTime := time.Now()

	if hardcodedCookie == "" || hardcodedCookie == "YOUR_ACTUAL_COOKIE_VALUE_HERE" {
		fmt.Printf("[%s] CRITICAL ERROR: Invalid hardcodedCookie. Job cannot run.\n", getCurrentTimestamp())
		fmt.Println(strings.Repeat("-", 60))
		return // Stop immediately
	}

	currentHeaders := make(map[string]string)
	for k, v := range baseHeaders {
		currentHeaders[k] = v
	}
	currentHeaders["Cookie"] = hardcodedCookie

	var targetSlotID int64
	availableSlotsURL := fmt.Sprintf(availableSlotsURLTemplate, courseOrEventID)

	fmt.Printf("[%s] Step 1: Fetching available slots from %s\n", getCurrentTimestamp(), availableSlotsURL)
	fetchStartTime := time.Now()
	req, err := http.NewRequest("GET", availableSlotsURL, nil)
	if err != nil {
		fmt.Printf("[%s] Error (Fetch Slots): Could not create request: %v\n", getCurrentTimestamp(), err)
		return
	}
	for k, v := range currentHeaders {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	respSlots, err := client.Do(req)
	fetchEndTime := time.Now()
	fmt.Printf("[%s] Fetch request took %.2f ms\n", getCurrentTimestamp(), float64(fetchEndTime.Sub(fetchStartTime).Milliseconds()))

	if err != nil {
		fmt.Printf("[%s] Error (Fetch Slots): Network request failed: %v\n", getCurrentTimestamp(), err)
		return
	}
	defer respSlots.Body.Close()

	if respSlots.StatusCode >= 400 {
		fmt.Printf("[%s] Error (Fetch Slots): HTTP Error: %d %s\n", getCurrentTimestamp(), respSlots.StatusCode, respSlots.Status)
		if respSlots.StatusCode == http.StatusUnauthorized || respSlots.StatusCode == http.StatusForbidden {
			fmt.Printf("[%s] Hint: Cookie/Auth Token likely expired or invalid.\n", getCurrentTimestamp())
		}
		bodyBytes, _ := io.ReadAll(respSlots.Body)
		fmt.Printf("Response Body (Fetch): %s...\n", string(bodyBytes[:min(300, len(bodyBytes))]))
		return
	}

	var availableSlots []map[string]interface{}
	var reader io.Reader
if strings.Contains(respSlots.Header.Get("Content-Encoding"), "gzip") {
    gzipReader, err := gzip.NewReader(respSlots.Body)
    if err != nil {
        fmt.Printf("[%s] Error: Failed to create GZIP reader: %v\n", getCurrentTimestamp(), err)
        return
    }
    defer gzipReader.Close()
    reader = gzipReader
} else {
    reader = respSlots.Body
}

bodySlots, err := io.ReadAll(reader)
if err != nil {
    fmt.Printf("[%s] Error (Fetch Slots): Could not read response body: %v\n", getCurrentTimestamp(), err)
    return
}
	if err != nil {
		fmt.Printf("[%s] Error (Fetch Slots): Could not read response body: %v\n", getCurrentTimestamp(), err)
		return
	}

	err = json.Unmarshal(bodySlots, &availableSlots)
	if err != nil {
		fmt.Printf("[%s] Error (Fetch Slots): Could not decode JSON response: %v\n", getCurrentTimestamp(), err)
		fmt.Printf("Response Text (Fetch): %s...\n", string(bodySlots[:min(300, len(bodySlots))]))
		return
	}

	fmt.Printf("[%s] Successfully fetched %d slots.\n", getCurrentTimestamp(), len(availableSlots))

	fmt.Printf("[%s] Step 2: Searching for target slot label: '%s'\n", getCurrentTimestamp(), targetSlotLabel)
	var foundSlot map[string]interface{}
	searchStartTime := time.Now()
	for _, slot := range availableSlots {
		if label, ok := slot["label"].(string); ok && label == targetSlotLabel {
			if idRaw, ok := slot["id"]; ok {
				switch idVal := idRaw.(type) {
				case int:
					targetSlotID = int64(idVal)
					foundSlot = slot
					fmt.Printf("[%s] Found target slot: ID = %d\n", getCurrentTimestamp(), targetSlotID)
					goto registration
				case float64:
					targetSlotID = int64(idVal)
					foundSlot = slot
					fmt.Printf("[%s] Found target slot: ID = %d\n", getCurrentTimestamp(), targetSlotID)
					goto registration
				case string:
					parsedID, err := strconv.ParseInt(idVal, 10, 64)
					if err == nil {
						targetSlotID = parsedID
						foundSlot = slot
						fmt.Printf("[%s] Found target slot: ID = %d\n", getCurrentTimestamp(), targetSlotID)
						goto registration
					} else {
						fmt.Printf("[%s] Warning: Found label match but ID '%s' is not a valid integer. Skipping.\n", getCurrentTimestamp(), idVal)
						continue
					}
				default:
					fmt.Printf("[%s] Warning: Found label match but ID '%v' has unexpected type. Skipping.\n", getCurrentTimestamp(), idRaw)
					continue
				}
			} else {
				fmt.Printf("[%s] Warning: Found label match but 'id' key is missing. Skipping.\n", getCurrentTimestamp())
				continue
			}
		}
	}
registration:
	searchEndTime := time.Now()
	if targetSlotID == 0 && foundSlot == nil {
		fmt.Printf("[%s] Error: Target slot label '%s' not found or had invalid ID among available slots.\n", getCurrentTimestamp(), targetSlotLabel)
		fmt.Println(strings.Repeat("-", 60))
		return
	}
	fmt.Printf("[%s] Search for target slot took %.2f ms\n", getCurrentTimestamp(), float64(searchEndTime.Sub(searchStartTime).Milliseconds()))

	fmt.Printf("[%s] Step 3: Attempting to register slot ID %d...\n", getCurrentTimestamp(), targetSlotID)
	payload := map[string]int64{
		"slot_id":     targetSlotID,
		"register_id": registerIDToUse,
	}
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("[%s] Error (Register Slot): Could not marshal JSON payload: %v\n", getCurrentTimestamp(), err)
		return
	}

	registerStartTime := time.Now()
	regReq, err := http.NewRequest("PUT", registerURL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		fmt.Printf("[%s] Error (Register Slot): Could not create register request: %v\n", getCurrentTimestamp(), err)
		return
	}
	for k, v := range currentHeaders {
		regReq.Header.Set(k, v)
	}

	regClient := &http.Client{Timeout: 25 * time.Second}
	respRegister, err := regClient.Do(regReq)
	registerEndTime := time.Now()
	fmt.Printf("[%s] Registration PUT request sent (took %.2f ms)\n", getCurrentTimestamp(), float64(registerEndTime.Sub(registerStartTime).Milliseconds()))

	if err != nil {
		fmt.Printf("[%s] Error (Register Slot): Network request failed: %v\n", getCurrentTimestamp(), err)
		goto final
	}
	defer respRegister.Body.Close()

	if respRegister.StatusCode >= 200 && respRegister.StatusCode < 300 {
		fmt.Printf("[%s] Registration SUCCESS! Status: %d\n", getCurrentTimestamp(), respRegister.StatusCode)
	
		var reader io.Reader
		if strings.Contains(respRegister.Header.Get("Content-Encoding"), "gzip") {
			gzipReader, err := gzip.NewReader(respRegister.Body)
			if err != nil {
				fmt.Printf("[%s] Error: Failed to create GZIP reader: %v\n", getCurrentTimestamp(), err)
				return
			}
			defer gzipReader.Close()
			reader = gzipReader
		} else {
			reader = respRegister.Body
		}
	
		regBodyBytes, err := io.ReadAll(reader)
		if err != nil {
			fmt.Printf("[%s] Error: Could not read response body: %v\n", getCurrentTimestamp(), err)
			return
		}
	
		var regResponseBody interface{}
		err = json.Unmarshal(regBodyBytes, &regResponseBody)
		if err == nil {
			fmt.Println("Response Body (Register - JSON):")
			regJSON, _ := json.MarshalIndent(regResponseBody, "", "  ")
			fmt.Println(string(regJSON))
		} else {
			fmt.Println("Response Body (Register - Non-JSON):")
			fmt.Println(string(regBodyBytes))
		}
	} else {
		fmt.Printf("[%s] Error (Register Slot): HTTP Error: %d %s\n", getCurrentTimestamp(), respRegister.StatusCode, respRegister.Status)
		if respRegister.StatusCode == http.StatusUnauthorized || respRegister.StatusCode == http.StatusForbidden {
			fmt.Printf("[%s] Hint: Cookie/Auth Token likely expired or invalid for registration.\n", getCurrentTimestamp())
		} else if respRegister.StatusCode == http.StatusBadRequest {
			fmt.Printf("[%s] Hint: Bad Request (400). Slot might be taken, full, payload invalid, or wrong HTTP method used (try POST?).\n", getCurrentTimestamp())
		} else if respRegister.StatusCode == http.StatusMethodNotAllowed {
			fmt.Printf("[%s] Hint: Method Not Allowed (405). The server expects a different HTTP method (e.g., POST instead of PUT).\n", getCurrentTimestamp())
		}
		regErrBodyBytes, _ := io.ReadAll(respRegister.Body)
		fmt.Printf("Response Body (Register Error): %s...\n", string(regErrBodyBytes[:min(500, len(regErrBodyBytes))]))
	}

final:
	jobEndTime := time.Now()
	fmt.Printf("[%s] Job run finished in %.2f ms.\n", getCurrentTimestamp(), float64(jobEndTime.Sub(jobStartTime).Milliseconds()))
	fmt.Println(strings.Repeat("-", 60))
}

func main() {
	if hardcodedCookie == "" || hardcodedCookie == "YOUR_ACTUAL_COOKIE_VALUE_HERE" {
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
		fmt.Println("!! CRITICAL Error: Please set the 'hardcodedCookie' variable          !!")
		fmt.Println("!! in the script with your actual Cookie value before running.        !!")
		fmt.Println("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
		os.Exit(1)
	}

	fmt.Println("Script starting up...")
	fmt.Println("Configuration:")
	fmt.Printf("  - Target Slot Label: '%s'\n", targetSlotLabel)
	fmt.Printf("  - Course/Event ID: %s\n", courseOrEventID)
	fmt.Printf("  - Register ID: %d\n", registerIDToUse)
	fmt.Printf("  - Fetch Slots URL: %s\n", fmt.Sprintf(availableSlotsURLTemplate, courseOrEventID))
	fmt.Printf("  - Register URL: %s (Using PUT method)\n", registerURL)
	fmt.Println("Scheduling job 'fetchAndRegisterTargetSlotJob' to run daily at 20:15:00...")
	fmt.Println("Ensure this script continues running until the scheduled time.")
	fmt.Println("!! IMPORTANT: Make sure your system clock is accurately synchronized !!")

	s := gocron.NewScheduler(time.Local)
	_, err := s.Every(1).Day().At("21:11").Do(fetchAndRegisterTargetSlotJob)
	if err != nil {
		fmt.Printf("Error scheduling job: %v\n", err)
		os.Exit(1)
	}

	s.StartAsync()

	fmt.Println("\nWaiting for scheduled job. Next run check in ~0.5 sec. Press Ctrl+C to exit.")

	var wg sync.WaitGroup
	wg.Add(1)
	// Keep the main goroutine alive
	select {}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}