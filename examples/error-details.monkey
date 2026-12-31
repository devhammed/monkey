# Inspect a primary diagnostic, an additional diagnostic, and the call trace.
load = fn() {
    require(DIR + "/invalid-module.monkey")
}

try {
    load()
} catch (err) {
    print("Primary: ", err.kind, ": ", err.message)

    print("Additional diagnostics: ", len(err.additional))
    array_each(err.additional, fn(detail) {
        print(detail.file, ":", detail.line, ":", detail.column, ": ", detail.kind, ": ", detail.message)
    })

    print("Call frames: ", len(err.trace))
    array_each(err.trace, fn(frame) {
        print(frame.name, " at ", frame.file, ":", frame.line, ":", frame.column)
    })
}
