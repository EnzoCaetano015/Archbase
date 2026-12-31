```rust
use std::sync::atomic::{AtomicBool, Ordering};
#[derive(Default)]
pub struct DirtyState { dirty: AtomicBool }
impl DirtyState {
    pub fn set(&self, value: bool) { self.dirty.store(value, Ordering::SeqCst); }
    pub fn get(&self) -> bool { self.dirty.load(Ordering::SeqCst) }
}
```
