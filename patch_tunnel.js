const fs = require('fs');
let code = fs.readFileSync('node/tunnel.go', 'utf8');

const oldPolicyLogic = \`        // 3. Check authorization policy
        // In real implementation, this would query the controller
        // For demo, we trust the policy has been enforced at tunnel initiation
        policyAllowed := true
        policyReason := "policy allows"

        // Hardcoded demo policy check
        if tunnelReq.FromService == "frontend" && n.ServiceName == "database" {
                policyAllowed = false
                policyReason = "policy blocks frontend→database"
        }\`;

const newPolicyLogic = \`        // 3. Check authorization policy from external Policy engine API
        policyAllowed := false
        policyReason := "policy denies"

        // Query the Policy plane via HTTP API
        policyURL := fmt.Sprintf("%s/api/policies/check?from=%s&to=%s", n.PolicyAPI, tunnelReq.FromService, n.ServiceName)
        resp, err := http.Get(policyURL)
        if err == nil {
                defer resp.Body.Close()
                var result map[string]bool
                if json.NewDecoder(resp.Body).Decode(&result) == nil {
                        policyAllowed = result["allowed"]
                        if policyAllowed {
                                policyReason = "policy allows"
                        }
                } else {
                        policyReason = "policy check response error"
                }
        } else {
                policyReason = "policy engine unreachable"
        }
\`;

code = code.replace(oldPolicyLogic, newPolicyLogic);

if (!code.includes('"net/http"')) {
    code = code.replace(
        '"net"',
        '"net"\\n\\t"net/http"'
    );
}

fs.writeFileSync('node/tunnel.go', code);
