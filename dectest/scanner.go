package dectest

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Scanner reads one complete decTest record at a time. Directives persist
// across records. A malformed record or read error stops the scan.
type Scanner struct {
	s        *bufio.Scanner
	line     int
	defaults Case
	c        *Case
	err      error

	// A bound of zero is distinct from an omitted directive in decTest.
	zeroMin, zeroMax bool
}

func NewScanner(r io.Reader) *Scanner {
	s := bufio.NewScanner(r)
	s.Buffer(nil, 4<<20)
	return &Scanner{s: s}
}

func (s *Scanner) Scan() bool {
	s.c = nil
	if s.err != nil {
		return false
	}
	for s.s.Scan() {
		s.line++
		if err := s.parse(s.s.Text()); err != nil {
			s.err = fmt.Errorf("decTest line %d: %w", s.line, err)
			return false
		}
		if s.c != nil {
			return true
		}
	}
	if err := s.s.Err(); err != nil {
		s.err = fmt.Errorf("decTest line %d: %w", s.line+1, err)
	}
	return false
}

func (s *Scanner) Case() *Case { return s.c }
func (s *Scanner) Err() error  { return s.err }

// fields treats quoted data as opaque. In particular, malformed decimal
// literals are inputs to conversion tests and must reach the decimal parser.
func fields(line string) ([]string, int, error) {
	arrow := -1
	var out []string
	for {
		line = strings.TrimLeft(line, " \t\r")
		if line == "" || strings.HasPrefix(line, "--") {
			return out, arrow, nil
		}
		if quote := line[0]; quote == '\'' || quote == '"' {
			var b strings.Builder
			for {
				line = line[1:]
				i := strings.IndexByte(line, quote)
				if i < 0 {
					return nil, -1, fmt.Errorf("unterminated quoted field")
				}
				b.WriteString(line[:i])
				line = line[i+1:]
				if line == "" || line[0] != quote {
					break
				}
				b.WriteByte(quote)
			}
			if len(line) > 0 && line[0] != ' ' && line[0] != '\t' && line[0] != '\r' {
				return nil, -1, fmt.Errorf("expected space after quoted field")
			}
			out = append(out, b.String())
		} else {
			i := strings.IndexAny(line, " \t\r")
			if i < 0 {
				i = len(line)
			}
			if line[:i] == "->" {
				if arrow >= 0 {
					return nil, -1, fmt.Errorf("multiple result separators")
				}
				arrow = len(out)
			}
			out = append(out, line[:i])
			line = line[i:]
		}
	}
}

func (s *Scanner) parse(line string) error {
	f, arrow, err := fields(line)
	if err != nil || len(f) == 0 {
		return err
	}
	if strings.HasSuffix(f[0], ":") {
		if len(f) != 2 {
			return fmt.Errorf("expected one value for %s", f[0])
		}
		return s.directive(strings.ToLower(f[0]), f[1])
	}
	if len(f) < 5 {
		return fmt.Errorf("%s: incomplete record", f[0])
	}
	c := s.defaults
	c.ID = f[0]
	op, ok := operations[strings.ToLower(f[1])]
	if !ok {
		return fmt.Errorf("%s: unknown operation %q", c.ID, f[1])
	}
	c.Op = op
	if arrow < 3 || arrow+1 >= len(f) {
		return fmt.Errorf("%s: expected operands, -> and result", c.ID)
	}
	for _, input := range f[2:arrow] {
		c.Inputs = append(c.Inputs, Data(input))
	}
	c.Output = Data(f[arrow+1])
	for _, name := range f[arrow+2:] {
		cond, ok := conditions[strings.ToLower(name)]
		if !ok {
			return fmt.Errorf("%s: unknown condition %q", c.ID, name)
		}
		c.Conditions |= cond
	}
	s.c = &c
	return nil
}

func (s *Scanner) directive(key, value string) error {
	switch key {
	case "version:", "dectest:":
		// The test driver visits each file individually.
		return nil
	case "rounding:":
		mode, ok := roundingModes[strings.ToLower(value)]
		if !ok {
			return fmt.Errorf("unknown rounding mode %q", value)
		}
		s.defaults.Mode = mode
		return nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("%s %w", key, err)
	}
	switch key {
	case "precision:":
		s.defaults.Prec = n
	case "maxexponent:":
		s.defaults.MaxScale = n
		s.zeroMax = n == 0
	case "minexponent:":
		s.defaults.MinScale = n
		s.zeroMin = n == 0
	case "clamp:":
		if n != 0 && n != 1 {
			return fmt.Errorf("invalid clamp %d", n)
		}
		s.defaults.Clamp = n == 1
	case "extended:":
		if n != 1 {
			return fmt.Errorf("unsupported extended setting %d", n)
		}
	default:
		return fmt.Errorf("unknown directive %q", key)
	}
	return nil
}
