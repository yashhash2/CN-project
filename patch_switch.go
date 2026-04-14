package main

import (
"os"
"strings"
)

func main() {
	content, _ := os.ReadFile("node/main.go")
	s := string(content)

	if !strings.Contains(s, "\"bufio\"") {
		s = strings.Replace(s, "\"flag\"", "\"bufio\"\n\t\"flag\"\n\t\"strings\"\n\t\"os\"", 1)
	}

	s = strings.Replace(s,
"action := flag.String(\"action\", \"listen\", \"Action: listen, connect, or demo\")",
"action := flag.String(\"action\", \"interactive\", \"Action: interactive, listen, connect, or demo\")",
1)

	oldS := "case \"listen\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tselect {}"
    
	newS := "case \"interactive\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tfmt.Printf(\"💬 Interactive mode ready.\\n\")\n\t\tfmt.Printf(\"   Type: connect <service> [message]\\n\")\n\t\tfmt.Printf(\"   (example: connect database Hello DB!)\\n\")\n\t\tscanner := bufio.NewScanner(os.Stdin)\n\t\tfor {\n\t\t\tfmt.Printf(\"\\n[%s] > \", *serviceName)\n\t\t\tif !scanner.Scan() {\n\t\t\t\tbreak\n\t\t\t}\n\t\t\ttext := strings.TrimSpace(scanner.Text())\n\t\t\tif text == \"\" {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tparts := strings.SplitN(text, \" \", 3)\n\t\t\tif parts[0] == \"connect\" && len(parts) >= 2 {\n\t\t\t\ttargetSvc := parts[1]\n\t\t\t\ttargetPort, ok := portMap[targetSvc]\n\t\t\t\tif !ok {\n\t\t\t\t\tfmt.Printf(\"Unknown service: %s. Available: frontend, backend, database\\n\", targetSvc)\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\tmsg := \"Hello from \" + *serviceName\n\t\t\t\tif len(parts) >= 3 {\n\t\t\t\t\tmsg = parts[2]\n\t\t\t\t}\n\t\t\t\ttargetAddress := fmt.Sprintf(\"localhost:%d\", targetPort)\n\t\t\t\tfmt.Printf(\"🔗 Connecting to %s at %s...\\n\", targetSvc, targetAddress)\n\t\t\t\tconn, err := node.ConnectToPeer(targetSvc, targetAddress)\n\t\t\t\tif err != nil {\n\t\t\t\t\tfmt.Printf(\"✗ Connection failed: %v\\n\", err)\n\t\t\t\t\tcontinue\n\t\t\t\t}\n\t\t\t\tfmt.Printf(\"✓ Connected! Sending message: '%s'\\n\", msg)\n\t\t\t\terr = node.SendMessage(conn, msg)\n\t\t\t\tif err != nil {\n\t\t\t\t\tfmt.Printf(\"✗ Failed to send message: %v\\n\", err)\n\t\t\t\t} else {\n\t\t\t\t\tfmt.Printf(\"✓ Message sent successfully\\n\")\n\t\t\t\t}\n\t\t\t\tconn.Close()\n\t\t\t} else {\n\t\t\t\tfmt.Printf(\"Unknown command. Use: connect <service> [message]\\n\")\n\t\t\t}\n\t\t}\n\n\tcase \"listen\":\n\t\tfmt.Printf(\"👂 Node listening for connections...\\n\")\n\t\tselect {}"

	s = strings.Replace(s, oldS, newS, 1)

	os.WriteFile("node/main.go", []byte(s), 0644)
}
