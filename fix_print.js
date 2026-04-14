const fs = require('fs');
let code = fs.readFileSync('node/tunnel.go', 'utf8');

const oldLoop = \`        buf := make([]byte, 4096)
        for {
                nBytes, err := conn.Read(buf)
                if err != nil {
                        log.Printf("[%s] Peer connection closed", n.ServiceName)
                        break
                }
                // Echo data back (demo)
                conn.Write(buf[:nBytes])
        }\`;

const newLoop = \`        buf := make([]byte, 4096)
        for {
                nBytes, err := conn.Read(buf)
                if err != nil {
                        log.Printf("[%s] Peer connection closed", n.ServiceName)
                        break
                }
                
                // Print the received message to stdout
                msgStr := string(buf[:nBytes])
                fmt.Printf("\\n📥 MESSAGE RECEIVED from %s: %s\\n", tunnelReq.FromService, msgStr)
                
                // Echo data back
                conn.Write(buf[:nBytes])
        }\`;

code = code.replace(oldLoop, newLoop);
fs.writeFileSync('node/tunnel.go', code);
console.log('Fixed message loop');
