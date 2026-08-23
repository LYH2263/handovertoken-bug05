package handovertoken

func formatID(prefix string, n uint64) string {
	const digits = "0123456789"
	var buf [32]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = digits[n%10]
		n /= 10
	}
	if i == len(buf) {
		i--
		buf[i] = '0'
	}
	copy(buf[i-1-len(prefix):i-1], prefix)
	buf[i-1] = '-'
	return string(buf[i-1-len(prefix):])
}
