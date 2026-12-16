package resp

import (
	"bufio"
	"errors"
	"strconv"
)

var (
	CRLF           = RespValue("\r\n")
	Ok             = RespValue("+OK\r\n")
	NullBulkString = RespValue("$-1\r\n")
	NullArray      = RespValue("*-1\r\n")

	ErrUnknownCommand  = errors.New("mini-redis: unknown command")
	ErrSyntaxError     = errors.New("mini-redis: syntax error")
	ErrInvalidArgCount = errors.New("mini-redis: invalid argument count")
)

type RespValue []byte

func SimpleStringData(value string) RespValue {
	return Write([]byte{'+'}, []byte(value))
}

func ErrorData(value string) RespValue {
	return Write([]byte{'-'}, []byte("ERR "), []byte(value))
}

func IntegerData(value int) RespValue {
	return Write([]byte{':'}, []byte(strconv.Itoa(value)))
}

func BulkStringData(value []byte) RespValue {
	return Write([]byte{'$'}, []byte(strconv.Itoa(len(value))), CRLF, value)
}

func ArrayData(elements [][]byte) RespValue {
	header := Write([]byte{'*'}, []byte(strconv.Itoa(len(elements))))

	n := len(header)
	for _, e := range elements {
		n += len(e)
	}

	buf := make(RespValue, 0, n)
	buf = append(buf, header...)
	for _, e := range elements {
		buf = append(buf, e...)
	}

	return buf
}

func Write(values ...[]byte) RespValue {
	n := len(CRLF)
	for _, v := range values {
		n += len(v)
	}

	buf := make([]byte, 0, n)
	for _, v := range values {
		buf = append(buf, v...)
	}
	buf = append(buf, CRLF...)

	return buf
}

func ExpectByte(r *bufio.Reader, want byte) error {
	b, err := r.ReadByte()
	if err != nil {
		return err
	}

	if b != want {
		return ErrSyntaxError
	}

	return nil
}

func ReadCRLF(r *bufio.Reader) error {
	if err := ExpectByte(r, '\r'); err != nil {
		return err
	}

	return ExpectByte(r, '\n')
}
