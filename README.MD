# ExpEval

ExpEval is short from Expression Evaluation. Designed to calculate mathematical expression.
ExpEal supports `+, -, *, /`, functions (need to register it with `.RegisterFunction`) and variables (`.SetVariable`)

## Installation

```bash
go get github.com/alexkapustin/expeval
```

## Examples

```javascript
2 + 2 * 2

// Output: 6
```

```javascript
2 + x
// requires x variable to be set
```
