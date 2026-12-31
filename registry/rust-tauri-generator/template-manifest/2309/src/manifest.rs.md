```rust
use std::path::{Component, PathBuf};
#[derive(Debug)]
pub struct Manifest { pub files: Vec<(PathBuf, String)> }
impl Manifest {
    pub fn parse(input: &str) -> Result<Self, String> {
        let mut files = Vec::new();
        for line in input.lines().map(str::trim).filter(|l| !l.is_empty() && !l.starts_with('#')) {
            let (path, template) = line.split_once('=').ok_or("invalid file mapping")?;
            let path = PathBuf::from(path.trim());
            if path.as_os_str().is_empty() || !path.components().all(|p| matches!(p, Component::Normal(_))) {
                return Err("invalid destination path".into());
            }
            if files.iter().any(|(previous, _)| previous == &path) { return Err("duplicate destination".into()); }
            files.push((path, template.trim().to_owned()));
        }
        Ok(Self { files })
    }
}
```
