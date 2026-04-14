const fs = require('fs');
let code = fs.readFileSync('controller/main.go', 'utf8');

const anchor = 'http.HandleFunc("/api/policies/remove", func(w http.ResponseWriter, r *http.Request) {';
const newCode = \`        http.HandleFunc("/api/policies/check", func(w http.ResponseWriter, r *http.Request) {
                enableCORS(w)
                if r.Method == "OPTIONS" {
                        return
                }

                from := r.URL.Query().Get("from")
                to := r.URL.Query().Get("to")

                allowed := policy.IsAllowed(from, to)
                w.Header().Set("Content-Type", "application/json")
                json.NewEncoder(w).Encode(map[string]bool{"allowed": allowed})
        })

        ` + anchor;

if (!code.includes('api/policies/check')) {
    code = code.replace(anchor, newCode);
    fs.writeFileSync('controller/main.go', code);
    console.log('Patched controller/main.go');
}
