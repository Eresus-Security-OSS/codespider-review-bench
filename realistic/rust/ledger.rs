use std::collections::{BTreeMap, BTreeSet};

use crate::{staging, Batch, StageError};

#[derive(Clone, Copy, Debug, Eq, PartialEq)]
pub enum ApplyStatus {
    Applied,
    Replay,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct ApplyResult {
    pub status: ApplyStatus,
    pub batch_total: u64,
    pub ledger_total: u64,
}

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum LedgerError {
    InvalidBatch(StageError),
    ConflictingReplay,
    ReceiptAlreadyRecorded,
    Overflow,
}

#[derive(Default)]
pub struct ReceiptLedger {
    batches: BTreeMap<String, staging::StagedBatch>,
    references: BTreeSet<String>,
    total_cents: u64,
}

impl ReceiptLedger {
    pub fn submit(&mut self, batch: Batch) -> Result<ApplyResult, LedgerError> {
        let staged = staging::stage(batch).map_err(LedgerError::InvalidBatch)?;
        if let Some(existing) = self.batches.get(&staged.key) {
            if existing.total_cents == staged.total_cents {
                return Ok(ApplyResult {
                    status: ApplyStatus::Replay,
                    batch_total: existing.total_cents,
                    ledger_total: self.total_cents,
                });
            }
            return Err(LedgerError::ConflictingReplay);
        }
        for receipt in &staged.receipts {
            if self.references.contains(&receipt.reference) {
                return Err(LedgerError::ReceiptAlreadyRecorded);
            }
        }
        let next_total = self.total_cents.checked_add(staged.total_cents).ok_or(LedgerError::Overflow)?;
        for receipt in &staged.receipts {
            self.references.insert(receipt.reference.clone());
        }
        let result = ApplyResult {
            status: ApplyStatus::Applied,
            batch_total: staged.total_cents,
            ledger_total: next_total,
        };
        self.batches.insert(staged.key.clone(), staged);
        self.total_cents = next_total;
        Ok(result)
    }

    pub fn total_cents(&self) -> u64 {
        self.total_cents
    }

    pub fn receipt_count(&self) -> usize {
        self.references.len()
    }
}
