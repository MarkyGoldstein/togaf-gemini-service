package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// Request represents the input for TOGAF analysis
type Request struct {
	CompanyName string `json:"company_name"`
	Industry   string `json:"industry"`
	Website    string `json:"website,omitempty"`
	Context    string `json:"context,omitempty"`
}

// Response represents the TOGAF analysis response
type Response struct {
	Analysis string `json:"analysis"`
	Error    string `json:"error,omitempty"`
}

// TOGAFPrompt generates the prompt for TOGAF analysis
func TOGAFPrompt(companyName, industry, website string) string {
	websiteInfo := ""
	if website != "" {
		websiteInfo = fmt.Sprintf("\nCompany website: %s", website)
	}
	
	return fmt.Sprintf(`You are a TOGAF enterprise architecture expert specializing in manufacturing and industrial companies.
Generate a detailed TOGAF analysis for %s, a company in the %s industry.%s

Include the following sections with substantial detail:
1. Company Overview - Industry, headquarters, employees, website, TOGAF maturity level
2. Business Model - Value propositions, customer segments, revenue model
3. Core Business Processes - Key business functions (at least 6)
4. Derived IT Architecture 
   - Business Architecture: organization, capabilities
   - Data Architecture: data assets, systems
   - Application Architecture: key applications
   - Technology Infrastructure: platforms, cloud, etc.
5. AI & Agentic Business Relevance
   - Business Value Weighting (1-10 score with justification)
   - At least 5 Priority AI Use Cases with value, complexity, priority
   - Agentic AI Opportunities - specific agents that could be built
6. Recommendations - at least 5 actionable items

Format as detailed markdown. Be specific to %s - do not use generic placeholders. Include real-world examples where applicable.
`, companyName, industry, websiteInfo, companyName)
}

func main() {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable not set")
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/togafanalyze", analyzeHandler(apiKey))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("TOGAF Gemini service starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func analyzeHandler(apiKey string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if req.CompanyName == "" || req.Industry == "" {
			http.Error(w, "company_name and industry are required", http.StatusBadRequest)
			return
		}

		analysis, err := callGemini(apiKey, req.CompanyName, req.Industry, req.Website)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(Response{Error: err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Response{Analysis: analysis})
	}
}

func callGemini(apiKey, companyName, industry, website string) (string, error) {
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent?key=%s", apiKey)

	prompt := TOGAFPrompt(companyName, industry, website)

	requestBody := map[string]interface{}{
		"contents": []map[string]interface{}{
			{
				"parts": []map[string]interface{}{
					{"text": prompt},
				},
			},
		},
		"generationConfig": map[string]interface{}{
			"temperature":     0.7,
			"maxOutputTokens": 8192,
			"topP":           0.95,
			"topK":           40,
		},
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call Gemini: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Gemini API error (%d): %s", resp.StatusCode, string(body))
	}

	var geminiResp map[string]interface{}
	if err := json.Unmarshal(body, &geminiResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	// Extract the generated text
	candidates, ok := geminiResp["candidates"].([]interface{})
	if !ok || len(candidates) == 0 {
		return "", fmt.Errorf("no response from Gemini")
	}

	candidate, ok := candidates[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid response format")
	}

	content, ok := candidate["content"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("no content in response")
	}

	parts, ok := content["parts"].([]interface{})
	if !ok || len(parts) == 0 {
		return "", fmt.Errorf("no parts in response")
	}

	part, ok := parts[0].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid part format")
	}

	text, ok := part["text"].(string)
	if !ok {
		return "", fmt.Errorf("no text in part")
	}

	return text, nil
}
