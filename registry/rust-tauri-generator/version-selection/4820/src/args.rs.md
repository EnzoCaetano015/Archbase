```rust
use std::str::FromStr;
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum TauriVersion { V1, V2 }
impl FromStr for TauriVersion {
    type Err = &'static str;
    fn from_str(value: &str) -> Result<Self, Self::Err> {
        match value { "1" => Ok(Self::V1), "2" => Ok(Self::V2), _ => Err("unsupported version") }
    }
}
```
