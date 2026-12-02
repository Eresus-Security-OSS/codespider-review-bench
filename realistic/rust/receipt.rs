#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Receipt {
    pub reference: String,
    pub cents: u64,
}

impl Receipt {
    pub fn new(reference: impl Into<String>, cents: u64) -> Self {
        Self { reference: reference.into(), cents }
    }
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Batch {
    pub key: String,
    pub receipts: Vec<Receipt>,
}

impl Batch {
    pub fn new(key: impl Into<String>, receipts: Vec<Receipt>) -> Self {
        Self { key: key.into(), receipts }
    }
}
