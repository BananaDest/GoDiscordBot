package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

func LoadSound(path string) ([][]byte, error) {
	buffer := make([][]byte, 0)
	file, err := os.Open(path)
	if err != nil {
		fmt.Printf("Error reading sound file: %v\n", err)
		return nil, err
	}
	var opuslen int16
	for {
		err := binary.Read(file, binary.LittleEndian, &opuslen)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			err := file.Close()
			if err != nil {
				return nil, err
			}
			return buffer, nil
		}
		if err != nil {
			fmt.Println("Error reading from dca file:", err)
			return nil, err
		}
		InBuf := make([]byte, opuslen)
		err = binary.Read(file, binary.LittleEndian, &InBuf)
		if err != nil {
			fmt.Println("Error reading from dca file:", err)
			return nil, err
		}
		buffer = append(buffer, InBuf)
	}
}
