const fs = require('fs');
let code = fs.readFileSync('node/tunnel.go', 'utf8');

code = code.replace(
    'conn.Write(buf[:nBytes])\n\t}',
    'fmt.Printf("\\n📥 MESSAGE RECEIVED from %s: %s\\n", tunnelReq.FromService, string(buf[:nBytes]))\n\t\t\tfmt.Printf("\\n[%s] > ", n.ServiceName)\n\n\t\tconn.Write(buf[:nBytes])\n\t}'
);

fs.writeFileSync('node/tunnel.go', code);
