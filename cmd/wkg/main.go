package main

import (
	"crypto/rand"
	"errors"
	"log"
	"os"
	"path/filepath"

	"go.jcbhmr.com/crossexec"
)

func writeRunningExecutable(dst string, data []byte) (err error) {
	info, err := os.Lstat(dst)
	if err != nil {
		return err
	}

	dstOld := filepath.Join(filepath.Dir(dst), rand.Text())
	dstNew := filepath.Join(filepath.Dir(dst), rand.Text())

	err = os.WriteFile(dstNew, data, info.Mode().Perm())
	if err != nil {
		return err
	}

	err = os.Rename(dst, dstOld)
	if err != nil {
		err = errors.Join(err, os.Remove(dstNew))
		return err
	}

	err = os.Rename(dstNew, dst)
	if err != nil {
		fixErr := os.Rename(dstOld, dst)
		err = errors.Join(err, os.Remove(dstNew))
		if fixErr != nil {
			panic(errors.Join(err, fixErr))
		}
		return err
	}

	err = os.Remove(dstOld)
	if err != nil {
		// acceptable
	}

	return nil
}

func main() {
	executable, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		log.Fatal(err)
	}

	err = writeRunningExecutable(executable, data)
	if err != nil {
		log.Fatal(err)
	}

	log.Fatal(crossexec.Exec(executable, os.Args, os.Environ()))
}
