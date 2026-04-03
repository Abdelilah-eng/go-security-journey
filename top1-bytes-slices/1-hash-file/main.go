package main 

import (
"fmt"
"crypto/sha256"
"crypto/subtle"
"errors"
"os"
)

func hashData(data []byte) ([]byte, error) {
    if len(data) == 0 {
        return nil, errors.New("empty data")
    }
    
    h := sha256.Sum256(data)
    return h[:], nil
}

func writeFile(path string, data []byte) error {
    if len(path) == 0 {
        return errors.New("empty path")
    }
    
    return os.WriteFile(path, data, 0644)
}

func readFile(path string) ([]byte, error) {
    if len(path) == 0 {
        return nil, errors.New("empty data")
    }
    
    return os.ReadFile(path)
}

func compar(h1 []byte, h2 []byte) (bool, error) {
    if len(h1) == 0 || len(h2) == 0 {
        return false, errors.New("invalid hash")
    }
    
    if len(h1) != len(h2) {
        return false, errors.New("size mismatch")
    }
    
    res := subtle.ConstantTimeCompare(h1, h2)
    return res == 1, nil
}

func main() {
    
    data := []byte("important file")
    
    h1, err := hashData(data)
    if err != nil {
        fmt.Println("Error :", err)
        return
    }
    
    err = writeFile("hash.txt", h1)
    if err != nil {
        fmt.Println("Error :", err)
        return 
    }
    
    h2, err := readFile("hash.txt")
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    ok, err := compar(h1, h2)
    if err != nil {
        fmt.Println("Error:", err)
        return
    }
    
    fmt.Println("integrity file", ok)
}
