mod ledger;
mod receipt;
mod staging;

pub use ledger::{ApplyResult, ApplyStatus, LedgerError, ReceiptLedger};
pub use receipt::{Batch, Receipt};
pub use staging::StageError;

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn replay_is_order_independent_and_does_not_double_count() {
        let mut ledger = ReceiptLedger::default();
        let first = Batch::new("close-1", vec![Receipt::new("r-2", 25), Receipt::new("r-1", 50)]);
        assert_eq!(ledger.submit(first).unwrap().status, ApplyStatus::Applied);
        let replay = Batch::new("close-1", vec![Receipt::new("r-1", 50), Receipt::new("r-2", 25)]);
        let result = ledger.submit(replay).unwrap();
        assert_eq!(result.status, ApplyStatus::Replay);
        assert_eq!(result.batch_total, 75);
        assert_eq!(ledger.total_cents(), 75);
        assert_eq!(ledger.receipt_count(), 2);
    }

    #[test]
    fn same_key_and_total_with_different_receipts_conflicts() {
        let mut ledger = ReceiptLedger::default();
        ledger.submit(Batch::new("close-2", vec![Receipt::new("r-original", 40)])).unwrap();
        let changed = Batch::new("close-2", vec![Receipt::new("r-changed", 40)]);
        assert_eq!(ledger.submit(changed), Err(LedgerError::ConflictingReplay));
        assert_eq!(ledger.total_cents(), 40);
        assert_eq!(ledger.receipt_count(), 1);
    }

    #[test]
    fn reference_conflict_does_not_reserve_the_new_batch_key() {
        let mut ledger = ReceiptLedger::default();
        ledger.submit(Batch::new("first", vec![Receipt::new("shared", 30)])).unwrap();
        let collision = Batch::new("retry-key", vec![Receipt::new("shared", 80)]);
        assert_eq!(ledger.submit(collision), Err(LedgerError::ReceiptAlreadyRecorded));
        let retry = Batch::new("retry-key", vec![Receipt::new("fresh", 20)]);
        assert_eq!(ledger.submit(retry).unwrap().status, ApplyStatus::Applied);
        assert_eq!(ledger.total_cents(), 50);
        assert_eq!(ledger.receipt_count(), 2);
    }

    #[test]
    fn overflow_leaves_batch_key_available_for_a_valid_retry() {
        let mut ledger = ReceiptLedger::default();
        ledger.submit(Batch::new("base", vec![Receipt::new("base-receipt", u64::MAX - 1)])).unwrap();
        let overflowing = Batch::new("later", vec![Receipt::new("later-receipt", 2)]);
        assert_eq!(ledger.submit(overflowing), Err(LedgerError::Overflow));
        let retry = Batch::new("later", vec![Receipt::new("later-receipt", 1)]);
        assert_eq!(ledger.submit(retry).unwrap().status, ApplyStatus::Applied);
        assert_eq!(ledger.total_cents(), u64::MAX);
        assert_eq!(ledger.receipt_count(), 2);
    }
}
