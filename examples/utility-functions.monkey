# Math functions use radians for trigonometry.
print(str_format("sin(30°) = %.2f", math_sin(30 * DEG_TO_RAD)))

name = str_ucwords(str_trim("  élise martin  "))
print(str_format("Hello, %s! Your initials start with %s.", name, str_slice(name, 0, 1)))

words = str_split("pear,apple,plum", ",")
short_words = array_filter(words, fn(word) { len(word) < 5 })
print("Short fruit names: ", array_join(array_sort(short_words, ASC), ", "))

try {
    math_sqrt(-1)
} catch (err) {
    print(err.message)
}
