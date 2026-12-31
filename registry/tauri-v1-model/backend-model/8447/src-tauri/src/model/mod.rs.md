```rust
use std::collections::HashMap;
use std::sync::RwLock;
#[derive(Clone, serde::Serialize)]
pub struct Item { pub id: String, pub name: String }
#[derive(Default)]
pub struct ModelManager { items: RwLock<HashMap<String, Item>> }
impl ModelManager {
    pub fn get(&self, id: &str) -> Result<Item, String> {
        let items = self.items.read().map_err(|_| "store unavailable".to_string())?;
        items.get(id).cloned().ok_or_else(|| "item not found".to_string())
    }
}
```
