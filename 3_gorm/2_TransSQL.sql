-- 题目2：事务语句
-- 假设有两个表： accounts 表（包含字段 id 主键， balance 账户余额）和 transactions 表（包含字段 id 主键， from_account_id 转出账户ID， to_account_id 转入账户ID， amount 转账金额）。
-- 要求 ：
-- 编写一个事务，实现从账户 A 向账户 B 转账 100 元的操作。在事务中，需要先检查账户 A 的余额是否足够，如果足够则从账户 A 扣除 100 元，向账户 B 增加 100 元，并在 transactions 表中记录该笔转账信息。如果余额不足，则回滚事务。

BEGIN TRANSACTION;

DECLARE @A_Balance DECIMAL(18, 2);

select @A_Balance = t.balance
from accounts t
where t.id = 'A_ID'
;

IF @A_Balance >= 100
BEGIN
    UPDATE accounts t1
    set t1.balance = t1.balance - 100
    where t1.id = 'A_ID'
    ;

    UPDATE accounts t2
    set t2.balance = t2.balance + 100
    where t2.id = 'B_ID'
    ;

    insert into transactions(from_account_id, to_account_id, amount)
    values('A_ID', 'B_ID', 100)
    ;

    commit TRANSACTION;

end
else
BEGIN
    rollback TRANSACTION;
end
