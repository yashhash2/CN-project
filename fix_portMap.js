const fs = require('fs');
let code = fs.readFileSync('node/main.go', 'utf8');

code = code.replace(/}?\\s+\\*port\\s*=\\s*portMap\\[\\*serviceName\\]\\s+}/g, '');
code = code.replace(
    'if !validServices[*serviceName] {\nlog.Fatalf("Invalid service name: %s", *serviceName)\n}',
    'if !validServices[*serviceName] {\nlog.Fatalf("Invalid service name: %s", *serviceName)\n}\n\n\tportMap := map[string]int{\n\t\t"frontend": 5001,\n\t\t"backend":  5002,\n\t\t"database": 5003,\n\t}\n\tif *port == 0 {\n\t\t*port = portMap[*serviceName]\n\t}'
);

fs.writeFileSync('node/main.go', code);
