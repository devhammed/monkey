# Put required parameters before parameters with defaults.

decode = fn(str, depth = 512) {
    return json_decode(str, depth);
};

print(decode('[1, [2]]'));    # Uses depth 512.
print(decode('[1, [2]]', 2)); # Overrides the default.

# An omitted argument's default can use earlier parameters.
scale = fn(value, factor = 2, offset = value) {
    return value * factor + offset;
};

print(scale(5));     # 15
print(scale(5, 10)); # 55
