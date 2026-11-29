package main

import "os"

func rebind(q string) string {
	if os.Getenv("DATABASE_URL") == "" {
		return q
	}
	// convert ? to $1, $2, ...
	var b []byte
	n := 0
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			n++
			b = append(b, '$')
			// append number
			num := n
			// simple: append digits
			digits := []byte{}
			for num > 0 {
				digits = append([]byte{byte('0' + num%10)}, digits...)
				num /= 10
			}
			b = append(b, digits...)
		} else {
			b = append(b, q[i])
		}
	}
	return string(b)
}
