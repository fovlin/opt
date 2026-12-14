package opt

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Value is a registered option. Parse calls Set with the option's text when
// it appears; switches receive "true".
type Value interface {
	NextIsOption() bool
	Set(string) error
}

type StringFlag struct {
	NextOption bool
	Value      *string
}

type BoolFlag struct {
	NextOption bool
	Value      *bool
}

func (stringValue StringFlag) Set(text string) error {
	*stringValue.Value = text
	return nil
}

func (boolValue BoolFlag) Set(text string) error {
	value, err := strconv.ParseBool(text)
	if err != nil {
		return err
	}
	*boolValue.Value = value
	return nil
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

// parsedValue is a value option whose text is converted by set.
type parsedValue struct {
	set func(string) error
}

func (v parsedValue) NextIsOption() bool {
	return true
}

func (v parsedValue) Set(text string) error {
	return v.set(text)
}

// valueVar registers value under its short and long names.
func (p *Parser) valueVar(value Value, shortName string, longName string) {
	if shortName != "" {
		if len(shortName) != 1 {
			panic("the length of the short parameter name must be equal to 1")
		}
		p.register("-"+shortName, value)
	}
	if longName != "" {
		p.register("--"+longName, value)
	}
}

func (p *Parser) IntVar(v *int, shortName string, longName string, defaultValue int) {
	*v = defaultValue
	p.valueVar(parsedValue{set: func(text string) error {
		number, err := strconv.Atoi(text)
		if err != nil {
			return err
		}
		*v = number
		return nil
	}}, shortName, longName)
}

func (p *Parser) Int64Var(v *int64, shortName string, longName string, defaultValue int64) {
	*v = defaultValue
	p.valueVar(parsedValue{set: func(text string) error {
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return err
		}
		*v = number
		return nil
	}}, shortName, longName)
}

func (p *Parser) UintVar(v *uint, shortName string, longName string, defaultValue uint) {
	*v = defaultValue
	p.valueVar(parsedValue{set: func(text string) error {
		number, err := strconv.ParseUint(text, 10, 0)
		if err != nil {
			return err
		}
		*v = uint(number)
		return nil
	}}, shortName, longName)
}

func (p *Parser) Float64Var(v *float64, shortName string, longName string, defaultValue float64) {
	*v = defaultValue
	p.valueVar(parsedValue{set: func(text string) error {
		number, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return err
		}
		*v = number
		return nil
	}}, shortName, longName)
}

func (p *Parser) DurationVar(v *time.Duration, shortName string, longName string, defaultValue time.Duration) {
	*v = defaultValue
	p.valueVar(parsedValue{set: func(text string) error {
		duration, err := time.ParseDuration(text)
		if err != nil {
			return err
		}
		*v = duration
		return nil
	}}, shortName, longName)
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

// Int describes an int option.
func Int(v *int, shortName string, longName string, defaultValue int) Option {
	return func(p *Parser) {
		p.IntVar(v, shortName, longName, defaultValue)
	}
}

// Int64 describes an int64 option.
func Int64(v *int64, shortName string, longName string, defaultValue int64) Option {
	return func(p *Parser) {
		p.Int64Var(v, shortName, longName, defaultValue)
	}
}

// Uint describes an uint option.
func Uint(v *uint, shortName string, longName string, defaultValue uint) Option {
	return func(p *Parser) {
		p.UintVar(v, shortName, longName, defaultValue)
	}
}

// Float64 describes a float64 option.
func Float64(v *float64, shortName string, longName string, defaultValue float64) Option {
	return func(p *Parser) {
		p.Float64Var(v, shortName, longName, defaultValue)
	}
}

// Duration describes a time.Duration option.
func Duration(v *time.Duration, shortName string, longName string, defaultValue time.Duration) Option {
	return func(p *Parser) {
		p.DurationVar(v, shortName, longName, defaultValue)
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

// scan walks the argument list from left to right. Options may be
// interspersed with positional arguments, and "--" ends option parsing.
func (p *Parser) scan(args []string) error {
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]

		switch {
		case arg == "--":
			p.args = append(p.args, args...)
			return nil
		case strings.HasPrefix(arg, "--"):
			rest, err := p.longOption(args, arg)
			if err != nil {
				return err
			}
			args = rest
		case strings.HasPrefix(arg, "-") && arg != "-":
			rest, err := p.shortOptions(args, arg)
			if err != nil {
				return err
			}
			args = rest
		default:
			p.args = append(p.args, arg)
		}
	}
	return nil
}

// longOption parses one "--name" or "--name=value" and returns the arguments
// left after consuming the option and, if needed, its value.
func (p *Parser) longOption(rest []string, arg string) ([]string, error) {
	name, value, inline := strings.Cut(arg, "=")
	option, ok := p.options[name]
	if !ok {
		return nil, fmt.Errorf("unknown option: %s", name)
	}
	p.seen[name] = true

	switch {
	case !option.NextIsOption():
		if inline {
			return nil, fmt.Errorf("%s does not take a value", name)
		}
		if err := option.Set("true"); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	case inline:
		if err := option.Set(value); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	default:
		if len(rest) == 0 {
			return nil, fmt.Errorf("missing value for %s", name)
		}
		if err := option.Set(rest[0]); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return rest[1:], nil
	}
	return rest, nil
}

// shortOptions parses a cluster such as "-abc". A value option ends the
// cluster: "-p8080" and "-p 8080" both set p to "8080".
func (p *Parser) shortOptions(rest []string, arg string) ([]string, error) {
	cluster := arg[1:]
	for index := 0; index < len(cluster); index++ {
		name := "-" + cluster[index:index+1]
		option, ok := p.options[name]
		if !ok {
			return nil, fmt.Errorf("unknown option: %s", name)
		}
		p.seen[name] = true

		if !option.NextIsOption() {
			if err := option.Set("true"); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			continue
		}

		value := cluster[index+1:]
		if value == "" {
			if len(rest) == 0 {
				return nil, fmt.Errorf("missing value for %s", name)
			}
			value = rest[0]
			rest = rest[1:]
		}
		if err := option.Set(value); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return rest, nil
	}
	return rest, nil
}

// ParseLine splits a command line into arguments. Single and double quotes
// group words, and a backslash escapes the next character outside single
// quotes.
func ParseLine(cmd string) []string {
	var (
		args    []string
		current strings.Builder
		quote   rune
		escaped bool
	)
	flush := func() {
		if current.Len() > 0 {
			args = append(args, current.String())
			current.Reset()
		}
	}

	for _, char := range cmd {
		switch {
		case escaped:
			current.WriteRune(char)
			escaped = false
		case char == '\\' && quote != '\'':
			escaped = true
		case quote != 0:
			if char == quote {
				quote = 0
			} else {
				current.WriteRune(char)
			}
		case char == '"' || char == '\'':
			quote = char
		case char == ' ' || char == '\t':
			flush()
		default:
			current.WriteRune(char)
		}
	}

	flush()
	return args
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

func IntVar(v *int, shortName string, longName string, defaultValue int) {
	defaultParser.IntVar(v, shortName, longName, defaultValue)
}

func Int64Var(v *int64, shortName string, longName string, defaultValue int64) {
	defaultParser.Int64Var(v, shortName, longName, defaultValue)
}

func UintVar(v *uint, shortName string, longName string, defaultValue uint) {
	defaultParser.UintVar(v, shortName, longName, defaultValue)
}

func Float64Var(v *float64, shortName string, longName string, defaultValue float64) {
	defaultParser.Float64Var(v, shortName, longName, defaultValue)
}

func DurationVar(v *time.Duration, shortName string, longName string, defaultValue time.Duration) {
	defaultParser.DurationVar(v, shortName, longName, defaultValue)
}

// Parse parses os.Args with the default parser. Registration and callbacks are
// cleared afterwards, so the package-level API can be used again in the same
// process. Code that parses more than one option table should use a Parser.
func Parse() error {
	if err := defaultParser.Parse(os.Args[1:]); err != nil {
		return err
	}
	clear(Options)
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
