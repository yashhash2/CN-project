package main

import (
"os"
"strings"
)

func main() {
	content, _ := os.ReadFile("node/main.go")
	code := string(content)

	if !strings.Contains(code, "bufio") {
		code = strings.Replace(code, "\"flag\"", "\"bufio\"\n\t\"flag\"\n\t\"strings\"\n\t\"os\"", 1)
	}

	code = strings.Replace(code,
"port := flag.Int(\"port\", 0, \"Listen port\")",
"port := flag.Int(\"port\", 0, \"Listen port\")\n\tpolicyAPI := flag.String(\"policy-api\", \"http://localhost:9002\", \"Policy API address\")",
1)

	code = strings.Replace(code,
"NewNode(*serviceName, *controller, *port)",
"NewNode(*serviceName, *controller, *policyAPI, *port)",
1)

	code = strings.Replace(code,
"action := flag.String(\"action\", \"listen\", \"Action: listen, connect, or demo\")",
"action := flag.String(\"action\", \"interactive\", \"Action: interactive, listen, connect, or demo\")",
1)

	code = strings.Replace(code,
"validServices := map[string]bool{",
"portMap := map[string]int{\n\t\t\"frontend\": 5001,\n\t\t\"backend\":  5002,\n\t\t\"database\": 5003,\n\t}\n\n\tvalidServices := map[string]bool{",
1)

	oldSwitch := "case \"listen\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tselect {}"
	
	newSwitch := "case \"interactive\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tfmt.Printf(\"💬 Interactive mode ready.\\n\")\n\t\tfmt.Printf(\"   Type: connect <service> [message]\\n\")\n\t\tfmt.Printf(\"   (example: connect database Hello DB!)\\n\")\n\t\tscanner := bufio.NewScanner(os.Stdin)\n\t\tfor {\n\t\t\tfmt.Printf(\"\\n[%s] > \", *serviceName)\n\t\t\tif !scanner.Scan() {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\ttext := strings.TrimSpace(scanner.Text())\n\t\t\tif text == \"\" {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tparts := strings.SplitN(text, \" \", 3)\n\t\t\tif parts[0] == \"connect\" && len(parts) >= 2 {\n\t\t\t\ttargetSvc := parts[1]\n\t\t\t\ttargetPort, ok := portMap[targetSvc]\n\t\t\t\tif !ok {\n\t\t\t\t\tfmt.Printf(\"Unknown service: %s. Available: frontend, backend, database\\n\", targetSvc)\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\tmsg := \"Hello from \" + *serviceName\n\t\t\t\tif len(parts) >= 3 {\n\t\t\t\t\tmsg = parts[2]\n\t\t\t\t}\n\t\t\t\ttargetAddress := fmt.Sprintf(\"localhost:%d\", targetPort)\n\t\t\t\tfmt.Printf(\"🔗 Connecting to %s at %s...\\n\", targetSvc, targetAddress)\n\t\t\t\tconn, err := node.ConnectToPeer(targetSvc, targetAddress)\n\t\t\t\tif err != nil {\n\t\t\t\t\tfmt.Printf(\"✗ Connection failed: %v\\n\", err)\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\tfmt.Printf(\"✓ Connected! Sending message: '%s'\\n\", msg)\n\t\t\t\terr = node.SendMessage(conn, msg)\n\t\t\t\tif err != nil {\n\t\t\t\t\tfmt.Printf(\"✗ Failed to send message: %v\\n\", err)\n\t\t\t\t} else {\n\t\t\t\t\tfmt.Printf(\"✓ Message sent successfully\\n\")\n\t\t\t\t}\n\t\t\t\tconn.Close()\n\t\t\t} else {\n\t\t\t\tfmt.Printf(\"Unknown command. Use: connect <service> [message]\\n\")\n\t\t\t}\n\t\t}\n\n\tcase \"listen\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tselect {}"
	
	code = strings.Replace(code, oldSwitch, newSwitch, 1)

	os.WriteFile("node/main.go", []byte(code), 0644)
}
