# verba

Zero-parser, zero-copy sMO binary localization runtime for Python using `memoryview`.

## Usage

```python
from verba import Verba

# Initialize runtime with sMO binary
with open("locales.smo", "rb") as f:
    v = Verba(f.read())

# Simple string
print(v.t("hello_world"))

# Parameter interpolation
print(v.t("welcome_user", {"name": "Alice"}))

# Dynamic plural with context
print(v.t("items_count", {"count": 1}, context="cart"))
```
