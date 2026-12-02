use std::collections::HashMap;

#[derive(Debug, PartialEq)]
pub enum ApplyError {
    Conflict,
    Overflow,
}

#[derive(Default)]
pub struct Ledger {
    seen: HashMap<(u64, u64), u64>,
    total: u64,
}

impl Ledger {
    pub fn apply(&mut self, tenant: u64, key: u64, amount: u64) -> Result<bool, ApplyError> {
        let id = (tenant, key);
        if let Some(&previous) = self.seen.get(&id) {
            return if previous == amount { Ok(false) } else { Err(ApplyError::Conflict) };
        }
        let next = self.total.checked_add(amount).ok_or(ApplyError::Overflow)?;
        self.seen.insert(id, amount);
        self.total = next;
        Ok(true)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn retries_are_idempotent_within_a_tenant_only() {
        let mut ledger = Ledger::default();
        assert_eq!(ledger.apply(3, 9, 7), Ok(true));
        assert_eq!(ledger.apply(3, 9, 7), Ok(false));
        assert_eq!(ledger.apply(3, 9, 8), Err(ApplyError::Conflict));
        assert_eq!(ledger.apply(4, 9, 11), Ok(true));
        assert_eq!(ledger.total, 18);
    }

    #[test]
    fn overflow_does_not_reserve_an_idempotency_key() {
        let mut ledger = Ledger::default();
        assert_eq!(ledger.apply(3, 1, u64::MAX - 1), Ok(true));
        assert_eq!(ledger.apply(3, 2, 2), Err(ApplyError::Overflow));
        assert_eq!(ledger.apply(3, 2, 1), Ok(true));
        assert_eq!(ledger.total, u64::MAX);
    }
}
