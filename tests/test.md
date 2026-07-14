# My Document

This is a test document for marklint.

## Getting Started

Here's an example:

```bash
npm install mypackage
```

## Configuration

| Option | Description | Default |
|--------|-------------|---------|
| debug  | Enable debug mode | false |
| port   | Server port | 8080 |

### Advanced Config

- Item one
- Item two
- Item three

## Heading Level Skip

#### This jumps from H2 to H4 — should trigger heading-skip

### A Subsection

## Consecutive Headings

### Section 1

### Section 1 duplicate

## Trailing Test   

Some text with trailing spaces   

## Images and Links

[]()

![Missing paren](https://example.com/

## Links

[Valid Link](https://example.com)

![Valid Image](https://example.com/photo.jpg "A photo")

## Conclusion

This document should trigger several lint rules.
