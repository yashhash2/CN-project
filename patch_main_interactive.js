const fs = require('fs');
let code = fs.readFileSync('node/main.go', 'utf8');

if (!code.includes('"bufio"')) {
    code = code.replace('"flag"', '"bufio"\n\t"flag"\n\t"strings"\n\t"os"');
}

const defaultAction = 'action := flag.String("action", "listen", "Action: listen, connect, or demo")';
const newAction = 'action := flag.String("action", "interactive", "Action: interactive, listen, connect, or demo")';
code = code.replace(defaultAction, newAction);

const oldSwitch = \`switch *action {
	case "listen":
		fmt.Printf("👂 Node listening for connections...\\n")
		select {}\`;

const newSwitch = \`switch *action {
	case "interactive":
		fmt.Printf("👂 Node listening for connections...\\n")
		fmt.Printf("💬 Interactive mode ready.\\n")
		fmt.Printf("   Type: connect <service> [message]\\n")
		fmt.Printf("   (example: connect database Hello DB!)\\n")
		
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Printf("\\n[%s] > ", *serviceName)
			if !scanner.Scan() {
				break
			}
			text := strings.TrimSpace(scanner.Text())
			if text == "" {
				continue
			}
			
			parts := strings.SplitN(text, " ", 3)
			if parts[0] == "connect" && len(parts) >= 2 {
				targetSvc := parts[1]
				targetPort, ok := portMap[targetSvc]
				if !ok {
					fmt.Printf("Unknown service: %s. Available: frontend, backend, database\\n", targetSvc)
					continue
				}
				
				msg := "Hello from " + *serviceName
				if len(parts) >= 3 {
					msg = parts[2]
				}
				
				targetAddress := fmt.Sprintf("localhost:%d", targetPort)
				fmt.Printf("🔗 Connecting to %s at %s...\\n", targetSvc, targetAddress)
				
				conn, err := node.ConnectToPeer(targetSvc, targetAddress)
				if err != nil {
					fmt.Printf("✗ Connection failed: %v\\n", err)
					continue
				}
				
				fmt.Printf("✓ Connected! Sending message: '%s'\\n", msg)
				err = node.SendMessage(conn, msg)
				if err != nil {
					fmt.Printf("✗ Failed to send message: %v\\n", err)
				} else {
					fmt.Printf("✓ Message sent successfully\\n")
				}
				conn.Close()
			} else {
				fmt.Printf("Unknown command. Use: connect <service> [message]\\n")
			}
		}

	case "listen":
		fmt.Printf("👂 Node listening for connections...\\n")
		select {}\`;

code = code.replace(oldSwitch, newSwitch);

fs.writeFileSync('node/main.go', code);
console.log('Patched interactive mode');
