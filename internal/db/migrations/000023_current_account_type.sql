-- 000023: D70 (2026-12-10, user decision) - add 'current' (Current Account)
-- to the account type enum.
--
-- A current account is where daily money moves through (salary in, bills
-- and card withdrawals out); it is kept distinct from savings, where money
-- sits. The British English label is deliberate: the household records in
-- the British standard and the type set should accommodate other countries
-- later, so the type is added now even where a household may merge the two.
--
-- The SQL side of the type list is the CHECK on account.account_type
-- (defined once in 000001, never widened before); the Go side is the
-- accountTypes slice (reference_accounts.go). No seed rows: existing
-- households create current accounts through the account form, and the
-- type appears in the nav tree with a 0 badge until one exists
-- (navTypeCounts includes zero counts by design).

-- +goose Up

ALTER TABLE account DROP CONSTRAINT account_account_type_check;
ALTER TABLE account ADD CONSTRAINT account_account_type_check
    CHECK (account_type IN
          ('savings','current','ewallet','credit_card','loan',
           'investment','cash','credits'));

-- +goose Down

ALTER TABLE account DROP CONSTRAINT account_account_type_check;
ALTER TABLE account ADD CONSTRAINT account_account_type_check
    CHECK (account_type IN
          ('savings','ewallet','credit_card','loan',
           'investment','cash','credits'));
