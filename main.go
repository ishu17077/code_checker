package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/ishu17077/code_checker/enums/language"
)

const dirPath = "./temp"

func init() {
	createTempDirIfNotExist()
}

func main() {
	app := fiber.New()
	app.Use(logger.New())
	app.Post("/run", postRun)
	app.Post("/autofix", postAutoFix)
	app.Post("/help", postHelp)
	if err := app.Listen(":3000"); err != nil {
		panic(err)
	}

}

func postRun(c fiber.Ctx) error {
	var body = c.Body()
	var jsonMap map[string]any
	if err := json.Unmarshal(body, &jsonMap); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Payload")
	}
	langRes, ok := jsonMap["language"]
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Language not provided."})
	}
	langStr, ok := langRes.(string)
	if !ok || langStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Language not provided"})
	}

	codeRes, ok := jsonMap["code"]
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Code not provided"})
	}
	codeStr, ok := codeRes.(string)
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Provide Base64 encoded code"})
	}

	codeBytes, errDec := base64.StdEncoding.DecodeString(codeStr)
	if errDec != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Provide Base64 encoded code"})
	}
	actualCode := string(codeBytes)
	langEnu := language.LanguageParser(langStr)
	var res string
	var err error
	switch langEnu {
	case language.C:
		res, err = CCodeSteps(actualCode)
	case language.Cpp:
		res, err = CppCodeSteps(actualCode)
	case language.Java:
		res, err = JavaCodeSteps(actualCode)
	case language.Python:
		res, err = PythonCodeSteps(actualCode)
	default:
		return c.Status(http.StatusNotAcceptable).JSON(fiber.Map{
			"success": false,
			"error":   "Undefined Language",
			"result":  res,
		})
	}

	if err != nil {
		return c.Status(http.StatusNotAcceptable).JSON(fiber.Map{
			"success": false,
			"error":   err.Error(),
			"result":  res,
		})

	}
	return c.Status(http.StatusAccepted).JSON(fiber.Map{
		"success": true,
		"error":   "",
		"result":  res,
	})
}

func postAutoFix(c fiber.Ctx) error {
	var body = c.Body()
	var jsonMap map[string]any
	if err := json.Unmarshal(body, &jsonMap); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Payload")
	}
	langRes, ok := jsonMap["language"]
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Language not provided."})
	}
	langStr, ok := langRes.(string)
	if !ok || langStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Language not provided"})
	}

	codeRes, ok := jsonMap["code"]
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Code not provided"})
	}
	codeStr, ok := codeRes.(string)
	if !ok {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Provide Base64 encoded code"})
	}

	codeBytes, errDec := base64.StdEncoding.DecodeString(codeStr)
	if errDec != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Provide Base64 encoded code"})
	}
	actualCode := string(codeBytes)
	langEnu := language.LanguageParser(langStr)
	var correctedCode string
	if langEnu == language.Python {
		correctedCode = applyPyFixes(actualCode)
	} else {
		correctedCode = applyCCppJavaFixes(actualCode)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"language":       langStr,
		"code":           codeStr,
		"corrected-code": correctedCode,
	})
}

func postHelp(c fiber.Ctx) error {
	var body = c.Body()
	var jsonMap map[string]string

	if err := json.Unmarshal(body, &jsonMap); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Payload")
	}
	query, ok := jsonMap["query"]
	if !ok || query == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No query in body provided",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"tips": matchKeywords(query),
	})
}

func CCodeSteps(code string) (string, error) {
	var randomStr, _ = generateRandomString(16)
	var fullDirPath = fmt.Sprintf("%s/%s", dirPath, randomStr)
	var filePath = fmt.Sprintf("%s/%s", fullDirPath, "main.c")
	var outputPath = fmt.Sprintf("%s/%s", fullDirPath, "main")
	defer cleanUp(fullDirPath)
	err := saveFile(filePath, fullDirPath, code)
	err = compileCCode(filePath, outputPath)
	if err != nil {
		return "", err
	}
	return executeBinary(outputPath)

}

func CppCodeSteps(code string) (string, error) {
	var randomStr, _ = generateRandomString(16)
	var fullDirPath = fmt.Sprintf("%s/%s", dirPath, randomStr)
	var filePath = fmt.Sprintf("%s/%s", fullDirPath, "main.cpp")
	var outputPath = fmt.Sprintf("%s/%s", fullDirPath, "main")
	defer cleanUp(fullDirPath)
	if err := saveFile(filePath, fullDirPath, code); err != nil {
		return "", err
	}

	if err := compileCppCode(filePath, outputPath); err != nil {
		return "", err
	}
	return executeBinary(outputPath)
}

func JavaCodeSteps(code string) (string, error) {
	var randomStr, _ = generateRandomString(16)
	var fullDirPath = fmt.Sprintf("%s/%s", dirPath, randomStr)
	var filePath = fmt.Sprintf("%s/%s", fullDirPath, "Solution.java")
	var className = "Solution"
	defer cleanUp(fullDirPath)
	if err := saveFile(filePath, fullDirPath, code); err != nil {
		return "", err
	}
	if err := compileJavaCode(filePath, fullDirPath); err != nil {
		return "", err
	}
	return runJavaCode(fullDirPath, className)
}

func PythonCodeSteps(code string) (string, error) {
	var randomStr, _ = generateRandomString(16)
	var fullDirPath = fmt.Sprintf("%s/%s", dirPath, randomStr)
	var filePath = fmt.Sprintf("%s/%s", fullDirPath, "main.py")
	defer cleanUp(fullDirPath)
	if err := saveFile(filePath, fullDirPath, code); err != nil {
		return "", err
	}
	return executePyCode(filePath)

}

func compileCCode(filePath string, outputPath string) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gcc", filePath, "-o", outputPath, "-lm")
	res, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Compilation Failed: %s %s", err.Error(), string(res))
	}
	return nil
}

func compileCppCode(filePath string, outputPath string) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "g++", filePath, "-o", outputPath)
	res, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Compilation Failed: %s %s", err.Error(), string(res))
	}
	return nil
}

func compileJavaCode(filepath, outputDir string) error {
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "javac", "-d", outputDir, filepath)

	res, err := cmd.CombinedOutput()

	if err != nil {
		return fmt.Errorf("Compilation Failed: %s %s", err.Error(), string(res))
	}
	return nil
}

func executePyCode(filePath string) (string, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	runCmd := exec.CommandContext(ctx, "python", filePath)
	res, err := runCmd.CombinedOutput()

	return string(res), err
}

func runJavaCode(classPath, className string) (string, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	runCmd := exec.CommandContext(ctx, "java", "-cp", classPath, className)

	res, err := runCmd.CombinedOutput()

	return string(res), err
}

func executeBinary(binaryFilePath string) (string, error) {
	var ctx, cancel = context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	runCmd := exec.CommandContext(ctx, binaryFilePath)
	res, err := runCmd.CombinedOutput()
	return string(res), err
}

func saveFile(filePath string, dirPath string, code string) error {
	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		return fmt.Errorf("Cannot create new directory: %w", err)
	}

	err = os.WriteFile(filePath, []byte(code), 0755)
	if err != nil {
		return fmt.Errorf("Cannot save file: %w", err)
	}
	return nil
}

func createTempDirIfNotExist() {
	_, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		if err := os.Mkdir(dirPath, 0755); err != nil {
			panic(err)
		}

	}
}

func generateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func cleanUp(path string) {
	go func(path string) {
		actualCmd := fmt.Sprintf("rm -rf %s", path)
		runCmd := exec.Command("sh", "-c", actualCmd)
		_, err := runCmd.CombinedOutput()
		if err != nil {
			fmt.Printf("Cannot delete temp directory contents")
		}
	}(path)
}

func applyCCppJavaFixes(rawCode string) string {

	spaceRegex := regexp.MustCompile(`[ \t]+`)

	bracketRegex := regexp.MustCompile(`(if|for|while|switch|catch)\(`)

	lines := strings.Split(rawCode, "\n")
	var formattedLines []string
	indentLevel := 0
	const indentString = "    " // 4 spaces

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine == "" {
			formattedLines = append(formattedLines, "")
			continue
		}

		cleanedLine := spaceRegex.ReplaceAllString(trimmedLine, " ")
		cleanedLine = bracketRegex.ReplaceAllStringFunc(cleanedLine, func(s string) string {
			return s[:len(s)-1] + " ("
		})

		if strings.HasPrefix(cleanedLine, "}") {
			indentLevel--
			if indentLevel < 0 {
				indentLevel = 0
			}
		}

		if shouldAddSemicolon(cleanedLine) {
			cleanedLine += ";"
		}

		currentIndent := strings.Repeat(indentString, indentLevel)
		formattedLines = append(formattedLines, currentIndent+cleanedLine)

		openBraces := strings.Count(cleanedLine, "{")
		closeBraces := strings.Count(cleanedLine, "}")
		indentLevel += (openBraces - closeBraces)
		if strings.HasPrefix(cleanedLine, "}") {
		}

	}

	return base64.StdEncoding.EncodeToString([]byte(strings.Join(formattedLines, "\n")))
}

func applyPyFixes(rawCode string) string {

	//? Remove extra spaces and fix brackets
	spaceRegex := regexp.MustCompile(`[ \t]+`)
	bracketRegex := regexp.MustCompile(`(if|for|while|switch|catch)\(`)

	lines := strings.Split(rawCode, "\n")
	var formattedLines []string
	indentLevel := 0
	const indentString = "    "

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "" {
			formattedLines = append(formattedLines, "")
			continue
		}

		cleanedLine := spaceRegex.ReplaceAllString(trimmedLine, " ")
		cleanedLine = bracketRegex.ReplaceAllStringFunc(cleanedLine, func(s string) string {
			return s[:len(s)-1] + " ("
		})

		if strings.HasPrefix(cleanedLine, "else:") ||
			strings.HasPrefix(cleanedLine, "elif ") ||
			strings.HasPrefix(cleanedLine, "except") ||
			strings.HasPrefix(cleanedLine, "finally:") {
			indentLevel--
			if indentLevel < 0 {
				indentLevel = 0
			}
		}

		// Apply Indent
		currentIndent := strings.Repeat(indentString, indentLevel)
		formattedLines = append(formattedLines, currentIndent+cleanedLine)
		codePart := strings.Split(cleanedLine, "#")[0]
		if strings.HasSuffix(strings.TrimSpace(codePart), ":") {
			indentLevel++
		}

	}
	//? Safety last /n addition at last
	return base64.StdEncoding.EncodeToString([]byte(strings.Join(formattedLines, "\n")))
}
func shouldAddSemicolon(line string) bool {

	if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") {
		return false
	}

	lastChar := line[len(line)-1:]

	if lastChar == ";" || lastChar == "{" || lastChar == "}" || lastChar == ">" || lastChar == ":" {
		return false
	}

	return true
}

func matchKeywords(query string) []string {
	var matches []string
	query = strings.ToLower(query)
	for keyword, tip := range predefinedTips {
		if strings.Contains(query, keyword) {
			matches = append(matches, tip)
		}
	}
	if len(matches) == 0 {
		matches = append(matches, "No specific tips found.")
	}
	return matches
}

var predefinedTips = map[string]string{
	"python":    "In Python, ensure your indentation is consistent (4 spaces recommended).",
	"c":         "In C, check for missing semicolons and memory leaks (free what you malloc).",
	"cpp":       "In C++, remember to use 'std::' namespace or include it.",
	"java":      "In Java, ensure your filename matches your public class name.",
	"loop":      "Check your loop termination condition to avoid infinite loops.",
	"bracket":   "Ensure every opening bracket '(' or '{' has a matching closing one.",
	"semicolon": "Most C-family languages require a semicolon ';' at the end of statements.",
	"print":     "Use 'fmt.Println' in Go, 'System.out.println' in Java, and 'print()' in Python.",
}
