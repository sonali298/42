package main

import (
	"fmt"
)

// Recursive function to read numbers and calculate sum of squares
// Yeh function tab tak chalega jab tak 'count' 0 nahi ho jata
func calculateSum(count int) int {
	if count == 0 {
		return 0
	}

	var num int
	fmt.Scan(&num) // Ek number read karo

	currentVal := 0
	if num > 0 {
		currentVal = num * num // Agar positive hai toh square karo
	}

	// Recursion: Current value + baaki bache hue numbers ka sum
	return currentVal + calculateSum(count-1)
}

// Recursive function to handle test cases
// Yeh function tab tak chalega jab tak 'testCases' 0 nahi ho jata
func solve(testCases int) {
	if testCases == 0 {
		return
	}

	var n int
	fmt.Scan(&n) // Har test case ke shuru mein integers ka count (X) padho

	ans := calculateSum(n) // Un numbers ka sum nikalo
	fmt.Println(ans)       // Output print karo

	solve(testCases - 1) // Agle test case ke liye khud ko call karo
}

func main() {
	var t int
	// Sabse pehle total number of test cases (N) padho
	_, err := fmt.Scan(&t)
	if err == nil {
		solve(t)
	}
}






package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"
)

func main() {
	// ---------------------------------------------------------
	// 👇 APNI DETAILS YAHAN BHARO (DHYAN SE) 👇
	// ---------------------------------------------------------
	email := "sonalibara1590@gmail.com"                                             // Tumhara official email
	gistURL := "https://gist.github.com/sonali298/55fd84a188e83cacaa53278075f9f6dd" // Mission 2 wala URL yahan daalo
	// ---------------------------------------------------------

	// 1. Password (TOTP) Generate karna
	password := generateTOTP(email)
	fmt.Println("Generated TOTP Password:", password)

	// 2. Request Data tayyar karna
	jsonData := map[string]string{
		"github_url":    gistURL,
		"contact_email": email,
	}
	jsonValue, _ := json.Marshal(jsonData)

	// 3. Request Bhejna
	url := "https://api.challenge.hennge.com/challenges/003"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonValue))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}

	// Headers aur Authorization set karna
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(email, password)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// 4. Response Print karna
	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Println("Status Code:", resp.StatusCode)
	fmt.Println("Response:", string(body))

	if resp.StatusCode == 200 {
		fmt.Println("\n✅ MISSION COMPLETE! Badhai ho bhai!")
	} else {
		fmt.Println("\n❌ Kuch gadbad hai. Gist URL aur Email check karo.")
	}
}

// TOTP Generation Logic (HMAC-SHA-512, 30s Step, 10 Digits)
func generateTOTP(userid string) string {
	secret := userid + "HENNGECHALLENGE003"

	// Time step logic (30 seconds)
	t := time.Now().Unix() / 30

	// Convert time to bytes (Big Endian)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(t))

	// HMAC-SHA-512 generation
	mac := hmac.New(sha512.New, []byte(secret))
	mac.Write(buf)
	sum := mac.Sum(nil)

	// Dynamic Truncation logic
	offset := sum[len(sum)-1] & 0x0f

	// Fix for Overflow: Extracting 4 bytes and converting to uint64
	binaryVal := uint64(binary.BigEndian.Uint32(sum[offset : offset+4]))

	// Masking to 31 bits as per RFC 4226 and modulo for 10 digits
	totp := (binaryVal & 0x7fffffff) % 10000000000

	// Formatting to 10 digits string (padding with zeros)
	return fmt.Sprintf("%010d", totp)
}
