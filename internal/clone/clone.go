package clone

import "bytes"

func Bytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	o := make([]byte, len(b))
	copy(o, b)
	return o
}

func Strings(in []string) []string {
	if in == nil {
		return nil
	}
	o := make([]string, len(in))
	copy(o, in)
	return o
}

func Equal(a, b []byte) bool { return bytes.Equal(a, b) }
