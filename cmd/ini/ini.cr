require "ini"

def usage(name : String)
  STDERR.puts <<-HELP
INI Files Handler — ALBANESE Research Lab

Usage: #{name} [-f file] <set|get|del> [section] [parameter] [value]

Commands:
  set    Set the value of a parameter in a section.
  get    Get sections names, parameters, or a parameter value.
  del    Delete a section or a parameter.

Flags:
  -f <file>   Target INI file ('-' for stdin/stdout)

Synopsis:
  #{name} -f <file> set <section> <parameter> <value>
  #{name} -f <file> get [section] [parameter]
  #{name} -f <file> del <section> [parameter]

  <> imperative, [] optative.
HELP
  exit 1
end

def parse_ini(content : String) : Hash(String, Hash(String, String))
  INI.parse(content)
end

def write_ini(ini : Hash(String, Hash(String, String)), io : IO)
  io.puts INI.build(ini, true)
end

# Parse arguments manually to support -f anywhere
file_path : String? = nil
args = [] of String

i = 0
while i < ARGV.size
  if ARGV[i] == "-f" && i + 1 < ARGV.size
    file_path = ARGV[i + 1]
    i += 2
  else
    args << ARGV[i]
    i += 1
  end
end

if args.size < 1
  usage(PROGRAM_NAME)
end

cmd = args[0]
section = args[1]?
param = args[2]?
value = args[3]?

unless cmd == "get" || cmd == "set" || cmd == "del"
  STDERR.puts "The first argument must be 'get', 'set', or 'del'."
  usage(PROGRAM_NAME)
end

stdin_mode = false
content : String

if file_path.nil? || file_path == "-"
  stdin_mode = true
  content = STDIN.gets_to_end
else
  if File.exists?(file_path.not_nil!)
    content = File.read(file_path.not_nil!)
  else
    content = ""
    File.write(file_path.not_nil!, "")
  end
end

ini = parse_ini(content)

case cmd
when "get"
  if section.nil?
    ini.keys.each { |s| puts s }
  elsif param.nil?
    ini[section]?.try(&.keys.each { |p| puts p })
  else
    puts ini[section]?.try(&.[param]?) || ""
  end
when "set"
  if section.nil? || param.nil? || value.nil?
    STDERR.puts "set requires <section> <parameter> <value>"
    usage(PROGRAM_NAME)
  end
  ini[section] ||= {} of String => String
  ini[section][param] = value

  if stdin_mode
    write_ini(ini, STDOUT)
  else
    File.write(file_path.not_nil!, INI.build(ini, true))
  end
when "del"
  if section.nil?
    usage(PROGRAM_NAME)
  end
  if param.nil?
    ini.delete(section)
  else
    ini[section]?.try(&.delete(param))
    if ini[section]?.try(&.empty?)
      ini.delete(section)
    end
  end

  if stdin_mode
    write_ini(ini, STDOUT)
  else
    File.write(file_path.not_nil!, INI.build(ini, true))
  end
end
