package resp

import (
	"bytes"
	"errors"
	"strconv"
)

var (
	CRLF           = []byte("\r\n")
	Ok             = []byte("+OK\r\n")
	NullBulkString = []byte("$-1\r\n")
	NullArray      = []byte("*-1\r\n")

	ErrUnknownCommand = errors.New("mini-redis: unknown command")
	ErrSyntaxError    = errors.New("mini-redis: syntax error")
)

func SimpleStringData(value string) ([]byte, error) {
	return Write([]byte{'+'}, []byte(value))
}

func ErrorData(value string) ([]byte, error) {
	return Write([]byte{'-'}, []byte(value))
}

func IntegerData(value int) ([]byte, error) {
	return Write([]byte{':'}, []byte(strconv.Itoa(value)))
}

func BulkStringData(value []byte) ([]byte, error) {
	return Write([]byte{'$'}, []byte(strconv.Itoa(len(value))), CRLF, value)
}

func ArrayData(count []byte, elements [][]byte) ([]byte, error) {
	buf, err := Write([]byte{'*'}, count, CRLF)
	if err != nil {
		return nil, err
	}

	for _, e := range elements {
		buf, err = Write(buf, e)
	}

	return buf, err
}

func Write(values ...[]byte) ([]byte, error) {
	// TODO(fcasibu): is this the correct way?
	buffer := bytes.NewBuffer([]byte{})

	for _, v := range values {
		// TODO(fcasibu): do we care if there is no value?
		_, err := buffer.Write(v)
		if err != nil {
			return nil, err
		}
	}

	_, err := buffer.Write(CRLF)
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
