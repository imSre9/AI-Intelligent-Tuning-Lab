package common

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// TimeSpend struct for time-consuming
type TimeSpend struct {
	Desc  string
	Count time.Duration
}

var (
	red    = "red"
	green  = "green"
	yellow = "yellow"

	ErrFlag     = ColorString(red, "[Error]")
	OKFlag      = ColorString(green, "[ok]")
	WarningFlag = ColorString(yellow, "[Warning]")
)

// CheckIPValidity args 0: origin IPs; returns 0: valid IPs; 1: error message
func CheckIPValidity(origin []string) ([]string, error) {
	if len(origin) == 0 {
		return nil, fmt.Errorf("find valid ip is null")
	}

	var valid, invalid, repeated []string
	var isCachedIP = make(map[string]bool, len(origin))
	for _, v := range origin {
		pureValue := strings.TrimSpace(v)

		// localhost is a special case
		if pureValue == "localhost" || pureValue == "127.0.0.1" || pureValue == "::1" {
			localIP := "localhost"
			if isCachedIP[localIP] {
				repeated = append(repeated, pureValue)
				continue
			}

			isCachedIP[localIP] = true
			valid = append(valid, pureValue)
			continue
		}

		address := net.ParseIP(pureValue)
		if address != nil {
			if isCachedIP[pureValue] {
				repeated = append(repeated, pureValue)
				continue
			}

			isCachedIP[pureValue] = true
			valid = append(valid, pureValue)
			continue
		}

		invalid = append(invalid, pureValue)
	}

	var errMsg string
	if len(invalid) != 0 {
		errMsg = fmt.Sprintf("find invalid ip: %v\n", strings.Join(invalid, ", "))
	}

	if len(repeated) != 0 {
		errMsg += fmt.Sprintf("find repeated ip: %v\n", strings.Join(repeated, ", "))
	}

	if len(errMsg) != 0 {
		return valid, fmt.Errorf("%v", errMsg)
	}

	if len(valid) == 0 {
		return nil, fmt.Errorf("find valid ip is null")
	}

	return valid, nil
}

// IsPathExist ...
func IsPathExist(path string) bool {
	_, err := os.Stat(path)
	if err == nil {
		return true
	}

	if os.IsExist(err) {
		return true
	}

	return false
}

func MaptoStruct(m interface{}, dest interface{}) error {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal [%+v] err:[%v]", m, err)
	}

	if len(jsonData) == 0 {
		return fmt.Errorf("map is null")
	}

	return json.Unmarshal(jsonData, dest)
}

// ColorString print content string by color
func ColorString(color string, content string) string {
	// 0x1B :is tag; [:start; 1: Highlight; 40: black background; 32: green foreground; 0: Restore default colors
	switch strings.ToUpper(color) {
	case "RED":
		return fmt.Sprintf("%c[1;40;31m%s%c[0m", 0x1B, content, 0x1B)
	case "GREEN":
		return fmt.Sprintf("%c[1;40;32m%s%c[0m", 0x1B, content, 0x1B)
	case "YELLOW":
		return fmt.Sprintf("%c[1;40;33m%s%c[0m", 0x1B, content, 0x1B)
	default:
		return content
	}
}

func ConvertoDest(src interface{}, dest interface{}) error {
	byte, err := json.Marshal(src)
	if err != nil {
		return fmt.Errorf("marshal [%+v] err:[%v]", src, err)
	}

	if len(byte) == 0 {
		return fmt.Errorf("src is null")
	}

	return json.Unmarshal(byte, dest)
}

// RemoveRepeated ...
func RemoveRepeated(s []string) []string {
	var result []string
	m := make(map[string]bool)
	for _, v := range s {
		if _, ok := m[v]; !ok {
			result = append(result, v)
			m[v] = true
		}
	}
	return result
}

// Stack ...
type Stack struct {
	data [1024]string
	top  int
}

// e.g. 5 ∈ [ 3 , 8 ]
var scopeExp = "([1-9]\\d*)\\s*∈\\s*\\[\\s*([1-9]\\d*)\\s*,\\s*([1-9]\\d*)\\s*\\]"

func Calculate(express string) (int64, error) {
	if len(express) == 0 {
		return 0, fmt.Errorf("express is null")
	}
	express = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(express, " ", ""), "\n", ""), "\r", ""), "\t", "")
	suffixExpress, err := convertToSuffixExpress(express)
	if err != nil {
		return 0, err
	}
	return calc(suffixExpress)
}
func priority(s byte) int {
	switch s {
	case '+':
		return 1
	case '-':
		return 1
	case '*':
		return 2
	case '/':
		return 2
	case '^':
		return 3
	}
	return 0
}

//	convertToSuffixExpress Convert infix expression to suffix expression
//
// input: "9+(3-1)*3+10/2" output: [9 3 1 - 3 * + 10 2 / +]
func convertToSuffixExpress(express string) (suffixExpress []string, err error) {
	var (
		opStack Stack // Operator stack
		i       int
	)
LOOP:
	// step1: Scan infix expression from left to right
	for i < len(express) {
		switch {
		//	1. If the operand is read, the operand is stored in the suffix expression.
		case express[i] >= '0' && express[i] <= '9':
			var number []byte // For example, the number 123 consists of '1', '2' and '3'
			for ; i < len(express); i++ {
				if express[i] < '0' || express[i] > '9' {
					break
				}
				number = append(number, express[i])
			}
			suffixExpress = append(suffixExpress, string(number))
		//	2. If operator is read：
		//	"(" case: Then it is pushed directly into the operator stack。
		case express[i] == '(':
			opStack.Push(fmt.Sprintf("%c", express[i]))
			i++
		//	")" case: The suffix expression in the operator stack is output until the left parenthesis is encountered.
		case express[i] == ')':
			for !opStack.IsEmpty() {
				data, _ := opStack.Pop()
				if data[0] == '(' {
					break
				}
				suffixExpress = append(suffixExpress, data)
			}
			i++
		//	supported operator: +, -, *, /, ^(power)
		case express[i] == '+' || express[i] == '-' || express[i] == '*' || express[i] == '/' || express[i] == '^':
			// a. If the operator stack is empty, it is pushed directly into the operator stack.
			if opStack.IsEmpty() {
				opStack.Push(fmt.Sprintf("%c", express[i]))
				i++
				continue LOOP
			}
			data, _ := opStack.Top()
			//	b. If the operator at the top of the operator stack is a bracket, it is directly pushed into the operator stack. (it can only be left parenthesis)
			if data[0] == '(' {
				opStack.Push(fmt.Sprintf("%c", express[i]))
				i++
				continue LOOP
			}
			//	c. If the priority is lower or equal than the operator at the top of the operator stack, the operator at the top of the stack is output to the suffix expression until the stack is empty or a higher priority than the current operator is found. And pushes the current operator into the operator stack.
			if priority(express[i]) <= priority(data[0]) {
				tmp := priority(express[i])
				for !opStack.IsEmpty() && tmp <= priority(data[0]) {
					suffixExpress = append(suffixExpress, data)
					opStack.Pop()
					data, _ = opStack.Top()
				}
				opStack.Push(fmt.Sprintf("%c", express[i]))
				i++
				continue LOOP
			}
			//	d. If the priority is higher than the operator at the top of the operator stack, it is directly pushed into the operator stack.
			opStack.Push(fmt.Sprintf("%c", express[i]))
			i++
		default:
			err = fmt.Errorf("invalid express:%s", string(express[i]))
			return
		}
	}
	//	step2. Pop up the operators in the operator stack in turn and store them in the suffix expression.
	for !opStack.IsEmpty() {
		data, _ := opStack.Pop()
		if data[0] == '#' {
			break
		}
		suffixExpress = append(suffixExpress, data)
	}
	return
}

// calc calculate the suffix expressions
func calc(suffixExpress []string) (result int64, err error) {
	var (
		num1    string
		num2    string
		opStack Stack // Operation stack, used to store operands and operators
	)
	// step1: Scan infix expression from left to right
	for i := 0; i < len(suffixExpress); i++ {
		var cur = suffixExpress[i]
		//	1. If the operator is read
		if cur[0] == '+' || cur[0] == '-' || cur[0] == '*' || cur[0] == '/' || cur[0] == '^' {
			//	Pop up two data from the operation stack for operation
			num1, err = opStack.Pop()
			if err != nil {
				return
			}
			num2, err = opStack.Pop()
			if err != nil {
				return
			}
			//	The first ejected data is B, and the later ejected data is A
			B, _ := strconv.ParseFloat(num1, 64)
			A, _ := strconv.ParseFloat(num2, 64)
			var res float64
			switch cur[0] {
			case '+':
				res = A + B
			case '-':
				res = A - B
			case '*':
				res = A * B
			case '/':
				res = A / B
			case '^':
				res = math.Pow(A, B)
			default:
				err = fmt.Errorf("invalid operation")
				return
			}
			//	push middle result
			opStack.Push(fmt.Sprintf("%.6f", res))
		} else {
			//	If the operand is read, press the stack directly
			opStack.Push(cur)
		}
	}
	//	After the calculation, the final result is saved at the top of the stack
	resultStr, err := opStack.Top()
	if err != nil {
		return
	}

	floatRes, err := strconv.ParseFloat(resultStr, 64)
	result = int64(floatRes)
	return
}

// IsEmpty ...
func (s *Stack) IsEmpty() bool {
	return s.top == 0
}

// Top ...
func (s *Stack) Top() (ret string, err error) {
	if s.top == 0 {
		err = fmt.Errorf("stack is empty")
		return
	}
	ret = s.data[s.top-1]
	return
}

// Push ...
func (s *Stack) Push(str string) {
	s.data[s.top] = str
	s.top++
}

// Pop ...
func (s *Stack) Pop() (ret string, err error) {
	if s.top == 0 {
		err = fmt.Errorf("stack is empty")
		return
	}
	s.top--
	ret = s.data[s.top]
	return
}

// EvaluateLogic Calculate result of conditional expression
func EvaluateLogic(expression string) bool {
	switch {
	case strings.Contains(expression, "|"):
		var orResult bool
		orExps := strings.Split(expression, "|")
		for _, exp := range orExps {
			if strings.Contains(exp, "&") {
				orResult = orResult || getANDResult(exp)
				continue
			}

			if orResult {
				return orResult
			}

			orResult = orResult || getSingleCondResult(exp)
		}

		return orResult
	case strings.Contains(expression, "&"):
		return getANDResult(expression)
	default:
		return getSingleCondResult(expression)
	}
}

func getANDResult(expression string) bool {
	andResult := true
	andExps := strings.Split(strings.TrimSpace(expression), "&")
	for _, exp := range andExps {
		andResult = andResult && getSingleCondResult(exp)
		if !andResult {
			return andResult
		}
	}

	return andResult
}

func getSingleCondResult(condition string) bool {
	trimSpaceCond := strings.TrimSpace(condition)
	switch {
	case strings.Contains(trimSpaceCond, ">="):
		compares := strings.Split(trimSpaceCond, ">=")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf >= rt
		}
	case strings.Contains(trimSpaceCond, ">"):
		compares := strings.Split(trimSpaceCond, ">")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf > rt
		}
	case strings.Contains(trimSpaceCond, "<="):
		compares := strings.Split(trimSpaceCond, "<=")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf <= rt
		}

	case strings.Contains(trimSpaceCond, "<"):
		compares := strings.Split(trimSpaceCond, "<")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf < rt
		}

	case strings.Contains(trimSpaceCond, "!="):
		compares := strings.Split(trimSpaceCond, "!=")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf != rt
		}
	case strings.Contains(trimSpaceCond, "="):
		compares := strings.Split(trimSpaceCond, "=")
		if len(compares) == 2 {
			lf := strings.TrimSpace(compares[0])
			rt := strings.TrimSpace(compares[1])

			return lf == rt
		}

	case strings.Contains(trimSpaceCond, "∈"):
		return scopeCondResult(trimSpaceCond)
	}

	return false
}

func scopeCondResult(matchStr string) bool {
	reg := regexp.MustCompile(scopeExp)
	if reg == nil {
		return false
	}

	if reg.MatchString(matchStr) {
		parts := strings.Split(matchStr, "∈")
		if len(parts) != 2 {
			return false
		}

		compared, _ := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)

		trimStr := strings.Trim(strings.Trim(strings.TrimSpace(parts[1]), "["), "]")
		rangeNos := strings.Split(trimStr, ",")

		lf, _ := strconv.ParseInt(strings.TrimSpace(rangeNos[0]), 10, 64)

		rt, _ := strconv.ParseInt(strings.TrimSpace(rangeNos[1]), 10, 64)

		if lf > rt {
			lf, rt = rt, lf
		}

		return compared >= lf && compared <= rt
	}

	return false
}

func GetExternalIP() (string, error) {
	netInterfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("net.Interfaces failed, err: %v", err.Error())
	}

	for _, iface := range netInterfaces {
		if iface.Flags&net.FlagUp != 0 {
			addrs, err := iface.Addrs()
			if err != nil {
				return "", err
			}

			for _, address := range addrs {
				if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
					if ipnet.IP.To4() != nil {
						return ipnet.IP.String(), nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("ip not found")
}

func IncreaseRatio(after, before float64) float64 {
	if before == 0 {
		return 0.0
	}

	return (after - before) * 100 / before
}

// Ping detect ip whether is reachable
func Ping(ip string, port string) error {
	if ip != "localhost" {
		ipMatch := net.ParseIP(ip)
		if ipMatch == nil {
			return fmt.Errorf("ip %v is invalid", ip)
		}
	}

	// check ping command existence
	var pingCmdExist = "true"
	whichPing := "which ping > /dev/null && echo true || echo false"
	output, _ := exec.Command("/bin/bash", "-c", whichPing).Output()
	if pingCmdExist != strings.TrimSpace(string(output)) {
		// if ping not existence, dial host
		addr := net.JoinHostPort(ip, port)
		connect, err := net.DialTimeout("tcp", addr, 3*time.Second)
		if err != nil || connect == nil {
			return fmt.Errorf("'%v:%v' is unreachable", ip, port)
		}

		connect.Close()
		return nil
	}

	// ping ip
	var pingTong = "true"
	pingCmd := fmt.Sprintf("ping -c 1 -w 1 %s > /dev/null && echo true || echo false", ip)
	output, _ = exec.Command("/bin/bash", "-c", pingCmd).Output()

	if pingTong == strings.TrimSpace(string(output)) {
		return nil
	}

	return fmt.Errorf("ip %v offline", ip)
}

// FormatInTable format content to a table string
func FormatInTable(data [][]string, shift ...string) string {
	if len(data) == 0 || len(data[0]) == 0 {
		return ""
	}

	shiftStr := strings.Join(shift, "")

	var maxes = make([]int, len(data[0]))
	for _, row := range data {
		for j, column := range row {
			if maxes[j] < len(strings.Trim(column, " \t")) {
				maxes[j] = len(strings.Trim(column, " \t"))
			}
		}
	}

	var fmtInfo string
	for index, row := range data {
		if index == 0 {
			fmtInfo += decorateString(maxes, shiftStr)
		}

		if len(row) != len(maxes) {
			continue
		}

		fmtInfo += shiftStr + "|"
		for j, len := range maxes {
			fmtInfo += fmt.Sprintf("%-"+fmt.Sprintf("%v", len)+"s|", strings.Trim(row[j], " \t"))
		}

		fmtInfo += fmt.Sprintln()

		if index == 0 || index == len(data)-1 {
			fmtInfo += decorateString(maxes, shiftStr)
		}
	}

	return fmt.Sprintln() + strings.TrimSuffix(fmtInfo, "\n")
}

func decorateString(maxes []int, shiftStr string) string {
	var decorateStr = shiftStr + "+"
	for _, len := range maxes {
		decorateStr += strings.ReplaceAll(fmt.Sprintf("%-"+fmt.Sprintf("%v", len)+"s+", ""), " ", "-")
	}

	return decorateStr + fmt.Sprintln()
}

// Runtime ...
func Runtime(start time.Time) TimeSpend {
	tc := time.Since(start)
	return TimeSpend{
		Desc:  fmt.Sprintf("use time %.3fs", tc.Seconds()),
		Count: tc}
}

// CalculateDuration
func CalculateDuration(start time.Time) string {
	cost := int64(Runtime(start).Count.Seconds())
	h := cost / 3600
	min := cost % 3600
	m := min / 60
	sec := min % 60

	if h >= 1 {
		return fmt.Sprintf("%dh%dm%vs", h, m, sec)
	}

	if m >= 1 {
		return fmt.Sprintf("%dm%vs", m, sec)
	}

	return fmt.Sprintf("%vs", sec)
}
