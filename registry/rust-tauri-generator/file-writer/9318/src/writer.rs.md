```rust
use std::{fs::{self, OpenOptions}, io::{self, Write}, path::{Component, Path}};
pub fn write_new(root: &Path, relative: &Path, contents: &[u8]) -> io::Result<()> {
    if relative.as_os_str().is_empty() || !relative.components().all(|p| matches!(p, Component::Normal(_))) {
        return Err(io::Error::new(io::ErrorKind::InvalidInput, "invalid relative path"));
    }
    let root = root.canonicalize()?;
    let destination = root.join(relative);
    let parent = destination.parent().ok_or_else(|| io::Error::new(io::ErrorKind::InvalidInput, "missing parent"))?.canonicalize()?;
    if !parent.starts_with(&root) { return Err(io::Error::new(io::ErrorKind::PermissionDenied, "outside destination")); }
    let mut file = OpenOptions::new().write(true).create_new(true).open(&destination)?;
    if let Err(error) = file.write_all(contents).and_then(|_| file.sync_all()) {
        drop(file);
        // Only this call's create_new result is eligible for cleanup.
        let _ = fs::remove_file(&destination);
        return Err(error);
    }
    Ok(())
}
```
