text = "item=7, stock=12"
print(regex_match("[0-9]+", text))
print(regex_find_all("([a-z]+)=([0-9]+)", text))
print(regex_replace("([a-z]+)=([0-9]+)", text, "$1: $2"))

# Captures include the full match at index 0; optional unmatched groups are null.
formatted = regex_replace_func("([a-z]+)=([0-9]+)", text, fn(match, captures) {
    str_upper(captures[1]) + ": " + captures[2]
})
print(formatted)
print(regex_split("[, ]+", "pear, apple plum"))

try {
    regex_match("[", text)
} catch (err) {
    print(err.message)
}
