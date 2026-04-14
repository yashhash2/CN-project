sed -i.bak '/controller := flag.String/a\
policyAPI := flag.String("policy-api", "http://localhost:9002", "Policy API address")
' node/main.go
sed -i.bak 's/NewNode(\*serviceName, \*controller, \*port)/NewNode(\*serviceName, \*controller, \*policyAPI, \*port)/g' node/main.go
