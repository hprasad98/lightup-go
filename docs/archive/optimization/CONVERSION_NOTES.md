# Python to Go Conversion Notes

## Converted Components from `lightctl_py/util.py`

### 1. LightupException → LightupError
- **Python**: Custom exception class inheriting from `Exception`
- **Go**: Custom error type implementing the `error` interface
- **Usage**: `NewLightupError(message string) *LightupError`

### 2. CliPrinter
- **Python**: Class with `__init__` and `print` methods
- **Go**: Struct with constructor and method
- **Features**: Supports both JSON and YAML output formats
- **Usage**:
  ```go
  printer := util.NewCliPrinter(useJSONFormat)
  printer.Print(data)
  ```

### 3. FileLoader
- **Python**: Class for loading JSON/YAML files
- **Go**: Struct with constructor and Load method
- **Features**: Loads files into `map[string]interface{}`
- **Usage**:
  ```go
  loader := util.NewFileLoader(useJSONFormat)
  data, err := loader.Load("file.yaml")
  ```

### 4. check_status_code → CheckStatusCode
- **Python**: Function checking HTTP status codes
- **Go**: Function with similar functionality
- **Features**: Logs debug info and returns LightupError on mismatch
- **Usage**: `CheckStatusCode(resp, expectedCode)`

## Key Differences

1. **Error Handling**: Go uses explicit error returns instead of exceptions
2. **Memory Management**: Go handles memory automatically but differently than Python
3. **Type System**: Go is statically typed, using `interface{}` for dynamic data
4. **Package Structure**: Go uses packages instead of Python modules

## Dependencies Added

- `gopkg.in/yaml.v3` - For YAML parsing support

## Example Usage

See `examples/util_example/main.go` for complete usage examples.
