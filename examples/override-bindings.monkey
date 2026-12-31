# Save the original builtin before replacing it.
original_print = print
print = fn(value) {
    original_print("Custom print: ", value)
}

original_version = VERSION
VERSION = "my script"
print(VERSION)

# Removing the override exposes the original builtin.
del print, VERSION
print("Original print is back: ", print == original_print)
print("Original VERSION is back: ", VERSION == original_version)
