package opt

import (
	"fmt"
	"os"
	"strings"
)

// Value is a registered option. Parse calls SetValue when the option appears.
type Value interface {
	NextIsOption() bool
	SetValue(string)
}

type StringFlag struct {
	NextOption bool
	Value      *string
}

type BoolFlag struct {
	NextOption bool
	Value      *bool
}

func (stringValue StringFlag) SetValue(arg string) {
	*stringValue.Value = arg
}

func (boolValue BoolFlag) SetValue(string) {
	*boolValue.Value = true
}

func (stringValue StringFlag) NextIsOption() bool {
	return stringValue.NextOption
}

func (boolValue BoolFlag) NextIsOption() bool {
	return boolValue.NextOption
}

// Parser holds one independent option table. Separate parsers share no state,
// so a program can parse global options and subcommand options in the same
// process, or reuse a parser for every line of a REPL.
type Parser struct {
	options   map[string]Value
	callbacks []func()
	args      []string
	seen      map[string]bool
}

func New() *Parser {
	return &Parser{
		options: make(map[string]Value),
		seen:    make(map[string]bool),
	}
}

func (p *Parser) register(name string, value Value) {
	if _, ok := p.options[name]; ok {
		panic("duplicate registration parameter: " + name)
	}
	p.options[name] = value
}

func (p *Parser) StringVar(v *string, shortName string, longName string, defaultValue string) {
	if len(shortName) != 0 {
		p.ShortStringVar(v, shortName, defaultValue)
	}
	if len(longName) != 0 {
		p.LongStringVar(v, longName, defaultValue)
	}
}

func (p *Parser) ShortStringVar(v *string, name string, defaultValue string) {
	if len(name) != 1 {
		panic("the length of the short parameter name must be equal to 1")
	}
	*v = defaultValue
	p.register("-"+name, StringFlag{NextOption: true, Value: v})
}

func (p *Parser) LongStringVar(v *string, name string, defaultValue string) {
	if len(name) == 0 {
		panic("the length of the long parameter name must be greater than 0")
	}
	*v = defaultValue
	p.register("--"+name, StringFlag{NextOption: true, Value: v})
}

func (p *Parser) BoolSwitch(v *bool, shortName string, longName string) {
	if len(shortName) != 0 {
		p.ShortBoolSwitch(v, shortName)
	}
	if len(longName) != 0 {
		p.LongBoolSwitch(v, longName)
	}
}

func (p *Parser) ShortBoolSwitch(v *bool, name string) {
	if len(name) != 1 {
		panic("the length of the short parameter name must be equal to 1")
	}
	p.register("-"+name, BoolFlag{Value: v})
}

func (p *Parser) LongBoolSwitch(v *bool, name string) {
	if len(name) == 0 {
		panic("the length of the long parameter name must be greater than 0")
	}
	p.register("--"+name, BoolFlag{Value: v})
}

func (p *Parser) BoolFunc(shortName string, longName string, function func()) {
	var boolValue bool
	if shortName != "" {
		p.ShortBoolSwitch(&boolValue, shortName)
	}
	if longName != "" {
		p.LongBoolSwitch(&boolValue, longName)
	}
	p.callbacks = append(p.callbacks, func() {
		if boolValue {
			function()
		}
	})
}

func (p *Parser) ShortBoolFunc(shortName string, function func()) {
	p.BoolFunc(shortName, "", function)
}

func (p *Parser) LongBoolFunc(longName string, function func()) {
	p.BoolFunc("", longName, function)
}

// Option registers one option on the parser built by ParseArgs.
type Option func(*Parser)

// String describes a string option.
func String(v *string, shortName string, longName string, defaultValue string) Option {
	return func(p *Parser) {
		p.StringVar(v, shortName, longName, defaultValue)
	}
}

// Bool describes a boolean switch.
func Bool(v *bool, shortName string, longName string) Option {
	return func(p *Parser) {
		p.BoolSwitch(v, shortName, longName)
	}
}

// Func describes a boolean switch that runs function when it is set.
func Func(shortName string, longName string, function func()) Option {
	return func(p *Parser) {
		p.BoolFunc(shortName, longName, function)
	}
}

// ParseArgs parses args with a throwaway parser built from options and returns
// the positional arguments. Use it when a program parses its command line once.
func ParseArgs(args []string, options ...Option) ([]string, error) {
	parser := New()
	for _, option := range options {
		option(parser)
	}
	if err := parser.Parse(args); err != nil {
		return nil, err
	}
	return parser.Args(), nil
}

// Parse reads args, which does not include the program name. Positional
// arguments are kept in Args in their original order; options may appear
// before, between or after them. A "--" ends option parsing and keeps every
// following argument positional. Registered BoolFunc callbacks run after a
// successful scan.
func (p *Parser) Parse(args []string) error {
	p.args = nil
	p.seen = make(map[string]bool)
	if err := p.scan(args); err != nil {
		return err
	}
	for _, callback := range p.callbacks {
		callback()
	}
	return nil
}

// Args returns the positional arguments of the last successful Parse.
func (p *Parser) Args() []string {
	return p.args
}

// Seen reports whether a spelling was present in the last successful Parse.
// The name includes its dashes, for example "--port" or "-p".
func (p *Parser) Seen(name string) bool {
	return p.seen[name]
}

func (p *Parser) scan(args []string) error {
	var lastValue Value
	var lastName string
	takeValue := func(value Value, name string) {
		lastValue, lastName = value, name
	}

scan:
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case lastValue != nil && lastValue.NextIsOption():
			lastValue.SetValue(arg)
			lastValue, lastName = nil, ""

		case arg == "--":
			p.args = append(p.args, args[index+1:]...)
			break scan

		case strings.HasPrefix(arg, "--") && strings.ContainsRune(arg, '='):
			name, value, _ := strings.Cut(arg, "=")
			option, ok := p.options[name]
			if !ok {
				return fmt.Errorf("unknown option: %v", name)
			}
			if !option.NextIsOption() {
				return fmt.Errorf("%s does not take a value", name)
			}
			option.SetValue(value)
			p.seen[name] = true

		case strings.HasPrefix(arg, "--"):
			option, ok := p.options[arg]
			if !ok {
				return fmt.Errorf("unknown option: %v", arg)
			}
			p.seen[arg] = true
			if option.NextIsOption() {
				takeValue(option, arg)
			} else {
				option.SetValue("")
			}

		case strings.HasPrefix(arg, "-") && arg != "-":
			name := arg[1:]
			for index := 0; index < len(name); index++ {
				option, ok := p.options["-"+name[index:index+1]]
				if !ok {
					return fmt.Errorf("unknown option: -%c", name[index])
				}
				p.seen["-"+name[index:index+1]] = true
				if index == len(name)-1 && option.NextIsOption() {
					takeValue(option, "-"+name[index:index+1])
				} else {
					option.SetValue("")
				}
			}

		default:
			p.args = append(p.args, arg)
		}
	}
	if lastValue != nil {
		return fmt.Errorf("missing value for %v", lastName)
	}
	return nil
}

// ParseLine splits a command line into arguments. Single and double quotes
// group words, and a backslash escapes the next character outside single
// quotes.
func ParseLine(cmd string) []string {
	var str string
	var result []string
	var escape, sinQuo, douQuo bool

	for _, char := range cmd {
		switch {
		case escape:
			escape = false
			str += string(char)

		case char == '\\' && !sinQuo:
			escape = true

		case char == '\'' && !douQuo:
			sinQuo = !sinQuo

		case char == '"' && !sinQuo:
			douQuo = !douQuo

		case (char == ' ' || char == '\t') && !sinQuo && !douQuo:
			if len(str) != 0 {
				result = append(result, str)
			}
			str = ""

		default:
			str += string(char)
		}
	}

	if len(str) != 0 {
		result = append(result, str)
	}

	return result
}

var defaultParser = New()

// Options is the option table of the default parser used by the package-level
// functions. Parse clears it after a successful run.
var Options = defaultParser.options

func StringVar(v *string, shortName string, longName string, defaultValue string) {
	defaultParser.StringVar(v, shortName, longName, defaultValue)
}

func ShortStringVar(v *string, name string, defaultValue string) {
	defaultParser.ShortStringVar(v, name, defaultValue)
}

func LongStringVar(v *string, name string, defaultValue string) {
	defaultParser.LongStringVar(v, name, defaultValue)
}

func BoolSwitch(v *bool, shortName string, longName string) {
	defaultParser.BoolSwitch(v, shortName, longName)
}

func ShortBoolSwitch(v *bool, name string) {
	defaultParser.ShortBoolSwitch(v, name)
}

func LongBoolSwitch(v *bool, name string) {
	defaultParser.LongBoolSwitch(v, name)
}

func BoolFunc(shortName string, longName string, function func()) {
	defaultParser.BoolFunc(shortName, longName, function)
}

func ShortBoolFunc(shortName string, function func()) {
	defaultParser.ShortBoolFunc(shortName, function)
}

func LongBoolFunc(longName string, function func()) {
	defaultParser.LongBoolFunc(longName, function)
}

// Parse parses os.Args with the default parser. Registration and callbacks are
// cleared afterwards, so the package-level API can be used again in the same
// process. Code that parses more than one option table should use a Parser.
func Parse() error {
	if err := defaultParser.Parse(os.Args[1:]); err != nil {
		return err
	}
	clear(Options)
	clear(defaultParser.seen)
	defaultParser.callbacks = nil
	return nil
}

func Args() []string {
	return defaultParser.Args()
}

// Seen reports whether a spelling was present in the last successful Parse.
func Seen(name string) bool {
	return defaultParser.Seen(name)
}
