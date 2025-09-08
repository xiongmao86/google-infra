# Handling Errors Correctly
---
### Avoid `errors.Fmt` When Wrapping Errors

The `errors.Fmt` function is for **creating a new error from scratch**, not for adding information to an **existing error**.

**The Wrong Way ❌**

Using `errors.Fmt` to wrap an existing error can cause you to lose important context.

```go
_, err := myFlakyFunction(id)
if err != nil {
	// Don't do this! You risk losing the original stack trace and annotations.
	return errors.Fmt("myFlakyFunction failed with id=%s: %w", id, err)
}
```

**The Right Way ✅**
Use `errors.WrapIf` instead. It's designed to preserve the original error while adding a new descriptive message.
```go
_, err := myFlakyFunction(id)
if err != nil {
	// This is the correct way to wrap an existing error.
	return errors.WrapIf(err, "myFlakyFunction failed with id=%s", id)
}
```

### Why `errors.WrapIf` Is Better
Using `errors.Fmt` to wrap an existing error can cause you to lose important context, like the original **stack trace** and any **annotations**.
Since `errors.Fmt`  creates a brand new error object, it discards the rich information from the previous error. This makes debugging much harder.

On the other hand, `errors.WrapIf` is designed specifically for this task. It **preserves the original error** and its associated
data while adding your new, descriptive message. It's the right tool for the job and is much less prone to user error.


