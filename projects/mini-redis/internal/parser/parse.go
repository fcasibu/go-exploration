package parser

import (
	"bufio"
	"io"
	"strconv"

	"miniredis/internal/resp"
)

func ParseArray(r *bufio.Reader) ([][]byte, error) {
	if err := resp.ExpectByte(r, '*'); err != nil {
		return nil, err
	}

	count, err := readLength(r)
	if err != nil {
		return nil, err
	}

	if count < 0 {
		return nil, resp.ErrSyntaxError
	}

	values := make([][]byte, 0, count)

	for range count {
		value, err := ParseBulkString(r)
		if err != nil {
			return nil, err
		}

		values = append(values, value)
	}

	return values, nil
}

func ParseBulkString(r *bufio.Reader) ([]byte, error) {
	if err := resp.ExpectByte(r, '$'); err != nil {
		return nil, err
	}

	length, err := readLength(r)
	if err != nil {
		return nil, err
	}

	if length < 0 {
		return nil, resp.ErrSyntaxError
	}

	buf := make([]byte, length)

	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}

	if err := resp.ReadCRLF(r); err != nil {
		return nil, err
	}

	return buf, nil
}

func readLength(r *bufio.Reader) (int, error) {
	line, err := r.ReadSlice('\n')
	if err != nil {
		return 0, err
	}

	if len(line) < 2 || line[len(line)-2] != '\r' {
		return 0, resp.ErrSyntaxError
	}

	return strconv.Atoi(string(line[:len(line)-2]))
}
