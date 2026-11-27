#!/usr/bin/env python3
import sys
import configparser
import os


def usage(name):
    print(f"""INI Files Handler — ALBANESE Research Lab

Usage: {name} [-f file] <set|get|del> [section] [parameter] [value]

Commands:
  set    Set the value of a parameter in a section.
  get    Get sections names, parameters, or a parameter value.
  del    Delete a section or a parameter.

Flags:
  -f <file>   Target INI file ('-' for stdin/stdout)

Synopsis:
  {name} -f <file> set <section> <parameter> <value>
  {name} -f <file> get [section] [parameter]
  {name} -f <file> del <section> [parameter]

  <> imperative, [] optative.
""", file=sys.stderr)
    sys.exit(1)


def load_ini(path):
    parser = configparser.ConfigParser()
    if path and path != "-" and os.path.exists(path):
        parser.read(path, encoding="utf-8")
    elif path and path != "-":
        # create empty file
        open(path, "a", encoding="utf-8").close()
    return parser


def write_ini(parser, path):
    if path is None or path == "-":
        parser.write(sys.stdout)
    else:
        with open(path, "w", encoding="utf-8") as f:
            parser.write(f)


def main():
    name = sys.argv[0]
    args = sys.argv[1:]

    # Parse -f manually (supports -f anywhere)
    file_path = None
    rest = []
    i = 0
    while i < len(args):
        if args[i] == "-f" and i + 1 < len(args):
            file_path = args[i + 1]
            i += 2
        else:
            rest.append(args[i])
            i += 1

    if len(rest) < 1:
        usage(name)

    cmd = rest[0]
    section = rest[1] if len(rest) > 1 else None
    param = rest[2] if len(rest) > 2 else None
    value = rest[3] if len(rest) > 3 else None

    if cmd not in ("get", "set", "del"):
        print("The first argument must be 'get', 'set', or 'del'.", file=sys.stderr)
        usage(name)

    stdin_mode = file_path is None or file_path == "-"

    if stdin_mode:
        # Read from stdin into a temp string; configparser needs a file-like object
        data = sys.stdin.read()
        parser = configparser.ConfigParser()
        parser.read_string(data)
    else:
        parser = load_ini(file_path)

    if cmd == "get":
        if not section:
            for s in parser.sections():
                print(s)
        elif not param:
            if parser.has_section(section):
                for p in parser.options(section):
                    print(p)
        else:
            if parser.has_section(section) and parser.has_option(section, param):
                print(parser.get(section, param))
            else:
                print("")
        sys.exit(0)

    if cmd == "set":
        if not section or not param or value is None:
            print("set requires <section> <parameter> <value>", file=sys.stderr)
            usage(name)
        if not parser.has_section(section):
            parser.add_section(section)
        parser.set(section, param, value)
        write_ini(parser, None if stdin_mode else file_path)
        sys.exit(0)

    if cmd == "del":
        if not section:
            usage(name)
        if not param:
            if parser.has_section(section):
                parser.remove_section(section)
        else:
            if parser.has_section(section) and parser.has_option(section, param):
                parser.remove_option(section, param)
            if parser.has_section(section) and not parser.options(section):
                parser.remove_section(section)
        write_ini(parser, None if stdin_mode else file_path)
        sys.exit(0)


if __name__ == "__main__":
    main()
