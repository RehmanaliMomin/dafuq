# Third-party notices

## thefuck

dafuq's correction rules (`internal/rules/`) are ports of the rules in
[thefuck](https://github.com/nvbn/thefuck), and the parity test data in
`testdata/parity/` is derived from thefuck's test suite (`tests/rules/`).
Shell integration and engine semantics follow thefuck's design.

```
The MIT License (MIT)

Copyright (c) 2015-2022 Vladimir Iakovlev

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
```

## Python's difflib

`internal/rules/difflib.go` is a Go port of the `SequenceMatcher` /
`get_close_matches` algorithm from CPython's `difflib` module (PSF License),
ported so that dafuq ranks suggestions exactly like thefuck.
