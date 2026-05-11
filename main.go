package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

const tokenPath = "/data/data/com.example.geminisu/files/token.txt"

func checkAuth(r *http.Request) bool {
	tokenBytes, err := os.ReadFile(tokenPath)
	if err != nil {
		return false
	}
	expectedToken := strings.TrimSpace(string(tokenBytes))
	if expectedToken == "" {
		return false
	}

	reqToken := r.URL.Query().Get("token")
	if reqToken == "" {
		reqToken = r.Header.Get("X-Gemini-Token")
	}

	return reqToken == expectedToken
}

// Minimal JSON-RPC MCP structures
type RPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type RPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func handleMCP(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := RPCResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
	}

	switch req.Method {
	case "initialize":
		resp.Result = map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"serverInfo": map[string]string{
				"name":    "Gemini SU Root MCP",
				"version": "1.0.0",
			},
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
		}
	case "tools/list":
		resp.Result = map[string]interface{}{
			"tools": []map[string]interface{}{
				{
					"name":        "execute_root_command",
					"description": "Executes a shell command as root",
					"inputSchema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"command": map[string]interface{}{
								"type":        "string",
								"description": "The shell command to execute",
							},
						},
						"required": []string{"command"},
					},
				},
			},
		}
	case "tools/call":
		var params struct {
			Name      string `json:"name"`
			Arguments struct {
				Command string `json:"command"`
			} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			resp.Error = map[string]interface{}{"code": -32602, "message": "Invalid params"}
		} else if params.Name != "execute_root_command" {
			resp.Error = map[string]interface{}{"code": -32601, "message": "Method not found"}
		} else {
			out, err := exec.Command("sh", "-c", params.Arguments.Command).CombinedOutput()
			isError := err != nil
			resp.Result = map[string]interface{}{
				"content": []map[string]interface{}{
					{
						"type": "text",
						"text": string(out),
					},
				},
				"isError": isError,
			}
		}
	default:
		resp.Error = map[string]interface{}{"code": -32601, "message": "Method not found"}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		html := `<!DOCTYPE html>
<html>
<head><title>Gemini SU</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>body{font-family:sans-serif;margin:20px;} input{padding:8px;width:70%;} button{padding:8px;}</style>
</head>
<body>
	<h2>Gemini SU WebUI</h2>
	<input id="cmd" placeholder="Enter shell command...">
	<button onclick="run()">Execute</button>
	<pre id="out" style="background:#eee;padding:10px;margin-top:10px;min-height:100px;white-space:pre-wrap;"></pre>
	<script>
		const token = new URLSearchParams(window.location.search).get('token');
		function run() {
			document.getElementById('out').innerText = "Running...";
			fetch('/run?token=' + token, {
				method: 'POST',
				body: document.getElementById('cmd').value
			})
			.then(r => r.text())
			.then(t => document.getElementById('out').innerText = t)
			.catch(e => document.getElementById('out').innerText = "Error: " + e);
		}
	</script>
</body>
</html>`
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	})

	http.HandleFunc("/run", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		cmdBytes, _ := io.ReadAll(r.Body)
		cmd := string(cmdBytes)

		out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
		if err != nil {
			w.Write([]byte(err.Error() + "\n" + string(out)))
			return
		}
		w.Write(out)
	})

	http.HandleFunc("/mcp", handleMCP)

	// Bind strictly to localhost
	http.ListenAndServe("127.0.0.1:5000", nil)
}
