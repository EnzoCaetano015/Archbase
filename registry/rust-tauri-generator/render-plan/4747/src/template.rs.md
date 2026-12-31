```rust
use std::collections::BTreeMap;
pub fn render(template: &str, values: &BTreeMap<String, String>) -> Result<String, String> {
    let mut result = template.to_owned();
    for (key, value) in values {
        if !key.chars().all(|c| c.is_ascii_alphanumeric() || c == '_') { return Err("invalid variable".into()); }
        result = result.replace(&format!("{{{{{key}}}}}"), value);
    }
    if result.contains("{{") { return Err("unresolved template variable".into()); }
    Ok(result)
}
```
