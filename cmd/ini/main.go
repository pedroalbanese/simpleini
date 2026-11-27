package main

import (
	"bytes"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/pedroalbanese/simpleini"
)

var (
	f = flag.String("f", "", "Target INI File ('-' for stdin/stdout)")
)

func usage() {
	fmt.Fprintf(os.Stderr, `INI Files Handler — ALBANESE Research Lab

Usage: %s [-f file] <set|get|del> [section] [parameter] [value]

Commands:
  set    Set the value of a parameter in a section.
  get    Get sections names, parameters, or a parameter value.
  del    Delete a section or a parameter.

Flags:
  -f <file>   Target INI file ('-' for stdin/stdout)

Synopsis:
  %s -f <file> set <section> <parameter> <value>
  %s -f <file> get [section] [parameter]
  %s -f <file> del <section> [parameter]

  <> imperative, [] optative.`, os.Args[0], os.Args[0], os.Args[0], os.Args[0])
}

func init() {
	flag.Usage = usage
}

func main() {
	flag.Parse()

	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	if flag.Arg(0) != "get" && flag.Arg(0) != "set" && flag.Arg(0) != "del" {
		fmt.Fprintln(os.Stderr, "The first argument must be 'get', 'set', or 'del'.")
		usage()
		os.Exit(1)
	}

	var file *os.File
	var err error
	if *f == "-" || *f == "" {
		file = os.Stdin
	} else {
		file, err = os.OpenFile(*f, os.O_RDWR|os.O_CREATE, 0755)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
	}

	if flag.Arg(0) == "del" && flag.Arg(1) != "" && flag.Arg(2) == "" {
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		simpleini.DeleteSection(ini, flag.Arg(1))

		if *f == "-" || *f == "" {
			fmt.Print(ini)
			os.Exit(0)
		}
		f, err := os.OpenFile(*f, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0755)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := ini.Write(f, true); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if flag.Arg(0) == "del" && flag.Arg(1) != "" && flag.Arg(2) != "" {
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		simpleini.DeleteProperty(ini, flag.Arg(1), flag.Arg(2))

		if *f == "-" || *f == "" {
			fmt.Print(ini)
			os.Exit(0)
		}
		f, err := os.OpenFile(*f, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0755)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		if err := ini.Write(f, true); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if flag.Arg(0) == "get" && flag.Arg(1) == "" {
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		for _, s := range ini.Sections() {
			fmt.Println(s)
		}
		os.Exit(0)
	}

	if flag.Arg(0) == "get" && flag.Arg(2) == "" {
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		props, err := ini.Properties(flag.Arg(1))
		if err != nil {
			log.Fatal(err)
		}
		for _, p := range props {
			fmt.Println(p)
		}
		os.Exit(0)
	}

	if flag.Arg(0) == "get" && flag.Arg(3) == "" {
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		str, err := ini.GetString(flag.Arg(1), flag.Arg(2))
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(str)
		os.Exit(0)
	}

	if flag.Arg(0) == "set" {
		if flag.Arg(1) == "" || flag.Arg(2) == "" || flag.Arg(3) == "" {
			fmt.Fprintln(os.Stderr, "set requires <section> <parameter> <value>")
			usage()
			os.Exit(1)
		}
		ini, err := simpleini.Parse(file)
		if err != nil {
			log.Fatal(err)
		}
		ini.SetString(flag.Arg(1), flag.Arg(2), flag.Arg(3))
		val, err := ini.GetString(flag.Arg(1), flag.Arg(2))
		if err != nil {
			log.Fatal(err)
		}
		if val != flag.Arg(3) {
			log.Fatal("Bad posterior value")
		}
		var buf bytes.Buffer
		if err := ini.Write(&buf, true); err != nil {
			log.Fatal("Write error: ", err)
		}
		if _, err := file.Seek(0, 0); err != nil {
			log.Fatal(err)
		}
		if *f == "-" || *f == "" {
			if err := ini.Write(os.Stdout, true); err != nil {
				log.Fatal(err)
			}
		} else {
			if err := ini.Write(file, true); err != nil {
				log.Fatal(err)
			}
		}
		os.Exit(0)
	}

	usage()
	os.Exit(1)
}
