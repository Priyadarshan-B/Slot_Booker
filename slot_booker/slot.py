import requests
import json
import sys
import datetime
import time
import schedule

# LC2 - 709 
# LC3 - 710
COURSE_OR_EVENT_ID = "710"  #3rd flr
AVAILABLE_SLOTS_URL_TEMPLATE = "https://ps.bitsathy.ac.in/api/ps_v2/slots/available?id={}"
REGISTER_URL = "https://ps.bitsathy.ac.in/api/ps_v2/slots/register"

# Go to the page you need to book open network tab refresh """https://ps.bitsathy.ac.in/api/ps_v2/course/materials?id=709&r=599199""" 
# find this here r value is important 
REGISTER_ID_TO_USE = 835824               
TARGET_SLOT_LABEL = "13 Aug 2025 (08:45 am - 12:20 pm)" 
# paste your cookie here 
HARDCODED_COOKIE = 'PS=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6IlBSSVlBREFSU0hBTiBCIiwiZW1haWwiOiJwcml5YWRhcnNoYW4uY3MyMkBiaXRzYXRoeS5hYy5pbiIsInVzZXJfaWQiOiI3Mzc2MjIxQ1MyNjkiLCJyb2xlX2lkIjoyLCJkZXB0IjoiMTIiLCJ5ZWFyIjoiSVYiLCJ5ZWFyX2dyb3VwIjoiSVYiLCJleHAiOjE3NTUwMTk1Njl9.7WUdedqWus89Qm_HLxj-0vH-Fynr8X5GVsGnPTbgPCM'                       


BASE_HEADERS = {
    'Accept': 'application/json, text/plain, /',
    'Accept-Encoding': 'gzip, deflate, br, zstd',
    'Accept-Language': 'en-GB,en;q=0.5',
    'Connection': 'keep-alive',
    'Content-Type': 'application/json',
    'Host': 'ps.bitsathy.ac.in',
    'Origin': 'https://ps.bitsathy.ac.in',
    'Sec-Fetch-Dest': 'empty',
    'Sec-Fetch-Mode': 'cors',
    'Sec-Fetch-Site': 'same-origin',
    'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:137.0) Gecko/20100101 Firefox/137.0'
}


def get_current_timestamp():
    """Returns a formatted timestamp for logging within the job."""
    return datetime.datetime.now().strftime("%Y-%m-%d %H:%M:%S.%f")[:-3] 

def fetch_and_register_target_slot_job():
    """Fetches slots, finds the target label, and attempts registration."""
    print(f"\n--- Running Job at {get_current_timestamp()} ---")
    job_start_time = time.perf_counter()

    if not HARDCODED_COOKIE or HARDCODED_COOKIE == 'YOUR_ACTUAL_COOKIE_VALUE_HERE':
        print(f"[{get_current_timestamp()}] CRITICAL ERROR: Invalid HARDCODED_COOKIE. Job cannot run.")
        print("-" * 60)
        return

    current_headers = BASE_HEADERS.copy()
    current_headers['Cookie'] = HARDCODED_COOKIE

    target_slot_id = None
    available_slots_url = AVAILABLE_SLOTS_URL_TEMPLATE.format(COURSE_OR_EVENT_ID)

    print(f"[{get_current_timestamp()}] Step 1: Fetching available slots from {available_slots_url}")
    try:
        fetch_start_time = time.perf_counter()
        response_slots = requests.get(available_slots_url, headers=current_headers, timeout=15)
        fetch_end_time = time.perf_counter()
        print(f"[{get_current_timestamp()}] Fetch request took {(fetch_end_time - fetch_start_time)*1000:.2f} ms")

        response_slots.raise_for_status()
        available_slots = response_slots.json()

        if not isinstance(available_slots, list):
             print(f"[{get_current_timestamp()}] Error (Fetch Slots): Expected a list, received {type(available_slots)}.")
             print(f"Response Text (Fetch): {response_slots.text[:300]}...")
             return

        print(f"[{get_current_timestamp()}] Successfully fetched {len(available_slots)} slots.")

    except requests.exceptions.Timeout as e:
        print(f"[{get_current_timestamp()}] Error (Fetch Slots): Request timed out: {e}")
        return
    except requests.exceptions.HTTPError as e:
        print(f"[{get_current_timestamp()}] Error (Fetch Slots): HTTP Error: {e.response.status_code} {e.response.reason}")
        if e.response.status_code in [401, 403]:
             print(f"[{get_current_timestamp()}] Hint: Cookie/Auth Token likely expired or invalid.")
        print(f"Response Body (Fetch): {e.response.text[:300]}...")
        return
    except json.JSONDecodeError:
         print(f"[{get_current_timestamp()}] Error (Fetch Slots): Could not decode JSON response.")
         print(f"Response Text (Fetch): {response_slots.text[:300]}...")
         return
    except requests.exceptions.RequestException as e:
        print(f"[{get_current_timestamp()}] Error (Fetch Slots): Network request failed: {e}")
        return
    except Exception as e:
        print(f"[{get_current_timestamp()}] Error (Fetch Slots): Unexpected error: {e}")
        return

    print(f"[{get_current_timestamp()}] Step 2: Searching for target slot label: '{TARGET_SLOT_LABEL}'")
    found_slot = None
    search_start_time = time.perf_counter()
    for slot in available_slots:
        if slot.get("label") == TARGET_SLOT_LABEL:
            potential_id = slot.get("id")
            if potential_id is not None:
                 try:
                     target_slot_id = int(potential_id) 
                     found_slot = slot
                     print(f"[{get_current_timestamp()}] Found target slot: ID = {target_slot_id}")
                     break 
                 except (ValueError, TypeError):
                      print(f"[{get_current_timestamp()}] Warning: Found label match but ID '{potential_id}' is not a valid integer. Skipping.")
                      continue
            else:
                print(f"[{get_current_timestamp()}] Warning: Found label match but 'id' key is missing or null. Skipping.")
                continue

    search_end_time = time.perf_counter()


    if target_slot_id is None:
        print(f"[{get_current_timestamp()}] Error: Target slot label '{TARGET_SLOT_LABEL}' not found or had invalid ID among available slots.")
        print("-" * 60)
        return 

    print(f"[{get_current_timestamp()}] Step 3: Attempting to register slot ID {target_slot_id}...")
    payload = {
        "slot_id": target_slot_id,
        "register_id": REGISTER_ID_TO_USE
    }

    try:
        register_start_time = time.perf_counter()
        response_register = requests.put(REGISTER_URL, headers=current_headers, json=payload, timeout=25)
        register_end_time = time.perf_counter()
        print(f"[{get_current_timestamp()}] Registration PUT request sent (took {(register_end_time - register_start_time)*1000:.2f} ms)")

        response_register.raise_for_status() 

        print(f"[{get_current_timestamp()}] Registration SUCCESS! Status: {response_register.status_code}")
        try:
            print("Response Body (Register):")
            print(json.dumps(response_register.json(), indent=2))
        except json.JSONDecodeError:
            print("Response Body (Register - Non-JSON):")
            print(response_register.text)

    except requests.exceptions.Timeout as e:
        print(f"[{get_current_timestamp()}] Error (Register Slot): Request timed out: {e}")
    except requests.exceptions.HTTPError as e:
        print(f"[{get_current_timestamp()}] Error (Register Slot): HTTP Error: {e.response.status_code} {e.response.reason}")
        if e.response.status_code in [401, 403]:
            print(f"[{get_current_timestamp()}] Hint: Cookie/Auth Token likely expired or invalid for registration.")
        elif e.response.status_code == 400: 
             print(f"[{get_current_timestamp()}] Hint: Bad Request (400). Slot might be taken, full, payload invalid, or wrong HTTP method used (try POST?).")
        elif e.response.status_code == 405:
             print(f"[{get_current_timestamp()}] Hint: Method Not Allowed (405). The server expects a different HTTP method (e.g., POST instead of PUT).")
        response_text = e.response.text if e.response and hasattr(e.response, 'text') else "[No response body]"
        print(f"Response Body (Register Error): {response_text[:500]}...")
    except requests.exceptions.RequestException as e:
        print(f"[{get_current_timestamp()}] Error (Register Slot): Network request failed: {e}")
    except Exception as e:
        print(f"[{get_current_timestamp()}] Error (Register Slot): Unexpected error: {e}")
    finally:
        job_end_time = time.perf_counter()
        print(f"[{get_current_timestamp()}] Job run finished in {(job_end_time - job_start_time)*1000:.2f} ms.")
        print("-" * 60)

if __name__== "__main__":
    if not HARDCODED_COOKIE or HARDCODED_COOKIE == 'YOUR_ACTUAL_COOKIE_VALUE_HERE':
        print("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
        print("!! CRITICAL Error: Please set the 'HARDCODED_COOKIE' variable          !!")
        print("!! in the script with your actual Cookie value before running.        !!")
        print("!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
        sys.exit(1)

    print("Script starting up...")
    print(f"Configuration:")
    print(f"  - Target Slot Label: '{TARGET_SLOT_LABEL}'")
    print(f"  - Course/Event ID: {COURSE_OR_EVENT_ID}")
    print(f"  - Register ID: {REGISTER_ID_TO_USE}")
    print(f"  - Fetch Slots URL: {AVAILABLE_SLOTS_URL_TEMPLATE.format(COURSE_OR_EVENT_ID)}")
    print(f"  - Register URL: {REGISTER_URL} (Using PUT method)") 
    print(f"Scheduling job 'fetch_and_register_target_slot_job' to run daily at 20:15:00...")
    print(f"Ensure this script continues running until the scheduled time.")
    print(f"!! IMPORTANT: Make sure your system clock is accurately synchronized !!")


    schedule.every().day.at("20:15:00").do(fetch_and_register_target_slot_job)

    print("\nWaiting for scheduled job. Next run check in ~0.5 sec. Press Ctrl+C to exit.")

    while True:
        schedule.run_pending()
        time.sleep(0.5) 