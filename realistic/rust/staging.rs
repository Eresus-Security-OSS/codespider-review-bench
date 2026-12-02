use crate::{Batch, Receipt};

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum StageError {
    InvalidBatch,
    DuplicateReference,
    AmountOverflow,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub(crate) struct StagedBatch {
    pub(crate) key: String,
    pub(crate) receipts: Vec<Receipt>,
    pub(crate) total_cents: u64,
}

pub(crate) fn stage(mut batch: Batch) -> Result<StagedBatch, StageError> {
    if batch.key.trim().is_empty() || batch.receipts.is_empty() {
        return Err(StageError::InvalidBatch);
    }
    let mut total_cents = 0u64;
    for receipt in &batch.receipts {
        if receipt.reference.trim().is_empty() || receipt.cents == 0 {
            return Err(StageError::InvalidBatch);
        }
        total_cents = total_cents.checked_add(receipt.cents).ok_or(StageError::AmountOverflow)?;
    }
    batch.receipts.sort_by(|left, right| left.reference.cmp(&right.reference));
    if batch.receipts.windows(2).any(|pair| pair[0].reference == pair[1].reference) {
        return Err(StageError::DuplicateReference);
    }
    Ok(StagedBatch { key: batch.key, receipts: batch.receipts, total_cents })
}
