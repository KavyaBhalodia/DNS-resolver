package main
import (
	"fmt"
	// "encoding/binary"
	// "bytes"
	// "net"
	"strings"
	// "time"

)
func encodeQName(name string) ([]byte, error) {
    // "dns.google.com" -> [3,'d','n','s', 6,'g'...'e', 3,'c','o','m', 0]
    if name == "" {
        return []byte{0}, nil
    }
    labels := strings.Split(name, ".")
    var out []byte
    for _, lab := range labels {
        if len(lab) == 0 || len(lab) > 63 {
            return nil, fmt.Errorf("bad label %q", lab)
        }
        out = append(out, byte(len(lab)))
        out = append(out, []byte(lab)...)
    }
    out = append(out, 0)
    return out, nil
}
func main() {
		fmt.Println(encodeQName("dns.google.com"))
}