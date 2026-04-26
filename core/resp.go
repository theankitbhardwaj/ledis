package core

import "errors"

// readLength reads the length of data, usually first integer of string
// returns length and delta
func readLength(data []byte) (int, int) {
	pos, length := 0, 0

	for pos = range data {
		b := data[pos]

		if !(b >= '0' && b <= '9') {
			return length, pos + 2
		}

		length = length*10 + int(b-'0')
	}

	return 0, 0
}

// readSimpleString() reads simple string, which is a string that starts with '+' and ends with '\r\n'
// returns string, delta and error
func readSimpleString(data []byte) (string, int, error) {
	pos := 1 // skips '+'

	for ; data[pos] != '\r'; pos++ {
	}

	return string(data[1:pos]), pos + 2, nil
}

func readError(data []byte) (string, int, error) {
	return readSimpleString(data)
}

// readInt64() reads an integer, which is a string that starts with ':' and ends with '\r\n'
// returns integer, delta and error
func readInt64(data []byte) (int64, int, error) {
	pos := 1 // skips ':'

	var value int64 = 0

	for ; data[pos] != '\r'; pos++ {
		value = value*10 + int64(data[pos]-'0')
	}

	return value, pos + 2, nil
}

// readBulkString() reads a bulk string, which is a string that starts with '$' and ends with '\r\n'
// returns string, delta and error
func readBulkString(data []byte) (string, int, error) {
	pos := 1 // skips '$'

	length, delta := readLength(data[pos:])
	pos += delta

	return string(data[pos : pos+length]), pos + length + 2, nil
}

func readArray(data []byte) (any, int, error) {
	pos := 1 // skips '*'

	count, delta := readLength(data[pos:])
	pos += delta

	elems := make([]any, count)
	for i := range elems {
		elem, delta, err := DecodeOne(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		elems[i] = elem
		pos += delta
	}
	return elems, pos, nil
}

func DecodeOne(data []byte) (any, int, error) {
	if len(data) == 0 {
		return nil, 0, errors.New("no data")
	}
	switch data[0] {
	case '+':
		return readSimpleString(data)
	case '-':
		return readError(data)
	case ':':
		return readInt64(data)
	case '$':
		return readBulkString(data)
	case '*':
		return readArray(data)
	}
	return nil, 0, nil
}

func Decode(data []byte) (any, error) {
	if len(data) == 0 {
		return nil, errors.New("no data")
	}
	value, _, err := DecodeOne(data)
	return value, err
}
