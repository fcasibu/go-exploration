package parser

import (
	"bufio"
	"strconv"

	"miniredis/internal/command"
	"miniredis/internal/resp"
)

// "*1\r\n$4\r\nPING\r\n"
func ParseArray(r *bufio.Reader) ([]byte, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	if b != '*' {
		return nil, resp.ErrSyntaxError
	}

	b, err = r.ReadByte()
	if err != nil {
		return nil, err
	}

	count, err := strconv.Atoi(string(b))
	if err != nil {
		return nil, err
	}

	_, err = r.Discard(2)
	if err != nil {
		return nil, err
	}

	return ParseBulkString(r, count)
}

func ParseBulkString(r *bufio.Reader, argCount int) ([]byte, error) {
	b, err := r.ReadByte()
	if err != nil {
		return nil, err
	}

	if b != '$' {
		return nil, resp.ErrSyntaxError
	}

	b, err = r.ReadByte()
	if err != nil {
		return nil, err
	}

	count, err := strconv.Atoi(string(b))
	if err != nil {
		return nil, err
	}

	_, err = r.Discard(2)
	if err != nil {
		return nil, err
	}

	cmd, err := r.Peek(count)
	if err != nil {
		return nil, err
	}

	c, err := command.New(cmd)
	if err != nil {
		return nil, err
	}

	data, err := c.Parse(r, argCount)
	if err != nil {
		return nil, err
	}

	return c.Execute(data)
}
